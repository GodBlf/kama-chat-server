package chat

import (
	"encoding/json"
	"kama-chat-server/internal/config"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/internal/model"
	"kama-chat-server/internal/service/kafka"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/enum/message/message_status_enum"
	"kama-chat-server/pkg/zlog"
	"log"
	"maps"
	"strings"
	"sync"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ChatServerInterface interface {
	Write(ctx *gin.Context, uuid string)
	Read(ctx *gin.Context, uuid string)
	SendMessageToTransmit(msg []byte)
}

type Server struct {
	Clients     map[string]*Client
	mutex       *sync.Mutex
	Transmit    chan []byte  // 转发通道
	Login       chan *Client // 登录通道
	Logout      chan *Client // 退出登录通道
	gormDB      *gorm.DB
	kafkaServer kafka.KafkaServiceInterface
}

func NewServer(db *gorm.DB, ka kafka.KafkaServiceInterface) *Server {
	return &Server{
		Clients:     make(map[string]*Client),
		mutex:       &sync.Mutex{},
		Transmit:    make(chan []byte, constants.CHANNEL_SIZE),
		Login:       make(chan *Client, constants.CHANNEL_SIZE),
		Logout:      make(chan *Client, constants.CHANNEL_SIZE),
		gormDB:      db,
		kafkaServer: ka,
	}
}

func (s *Server) Write(ctx *gin.Context, uuid string) {
	zlog.Info("ws write goroutine start")
	client := s.Clients[uuid]
	for back := range client.SendBack {
		err := client.Conn.Write(ctx, websocket.MessageText, back.Message)
		if err != nil {
			zlog.Error(err.Error())
			return
		}
		err = s.gormDB.Model(&model.Message{}).Where("uuid = ?", back.Uuid).Update("status", message_status_enum.Sent).Error
		if err != nil {
			zlog.Error(err.Error())
		}
	}
}

var messageMode = config.GetConfig().KafkaConfig.MessageMode

func (s *Server) Read(ctx *gin.Context, uuid string) {
	zlog.Info("ws read goroutine start")
	client := s.Clients[uuid]
	for {
		msgType, bytes, err := client.Conn.Read(ctx)
		if err != nil {
			zlog.Error(err.Error())
			return
		}
		zlog.Debug("消息类型", zap.Any("msgType", msgType))
		msg := &request.ChatMessageRequest{}
		if err = json.Unmarshal(bytes, msg); err != nil {
			zlog.Error(err.Error())
		}
		zlog.Info("收到消息", zap.Any("msg", msg))
		if messageMode == "channel" {
			for len(s.Transmit) < constants.CHANNEL_SIZE && len(client.SendTo) > 0 {
				sendToMsg := <-client.SendTo
				s.SendMessageToTransmit(sendToMsg)
			}
			if len(s.Transmit) < constants.CHANNEL_SIZE {
				s.SendMessageToTransmit(bytes)
			} else if len(client.SendTo) < constants.CHANNEL_SIZE {
				client.SendTo <- bytes
			} else {
				err := client.Conn.Write(ctx, websocket.MessageText, []byte("由于目前同一时间过多用户发送消息，消息发送失败，请稍后重试"))
				if err != nil {
					zlog.Error(err.Error())
				}
			}
		} else {
			//todo:kafka发送消息
		}

	}
}

func (s *Server) SendMessageToTransmit(msg []byte) {
	s.mutex.Lock()
	s.Transmit <- msg
	s.mutex.Unlock()

}

func (s *Server) SendClientToLogin(client *Client) {
	s.mutex.Lock()
	s.Login <- client
	s.mutex.Unlock()

}

func (s *Server) SendClientToLogout(client *Client) {
	s.mutex.Lock()
	s.Logout <- client
	s.mutex.Unlock()

}

func (s *Server) RemoveClient(uuid string) {
	s.mutex.Lock()
	maps.DeleteFunc(s.Clients, func(str string, client *Client) bool {
		return str == uuid
	})
	s.mutex.Unlock()
}

func (s *Server) ClientLogout(clientId string) (string, int) {
	kafkaConfig := config.GetConfig().KafkaConfig
	client := s.Clients[clientId]
	if client != nil {
		if kafkaConfig.MessageMode == "channel" {
			s.SendClientToLogout(client)
		} else {
			//todo:kafka发送消息通知用户下线
		}
		err := client.Conn.CloseNow()
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		close(client.SendTo)
		close(client.SendBack)
	}
	return "退出成功", 0
}

func (s *Server) NewClient(c *gin.Context, clientId string) {
	kafkaConfig := config.GetConfig().KafkaConfig
	opts := &websocket.AcceptOptions{
		InsecureSkipVerify: true, // 允许跨域（视你的需求而定）
	}
	conn, err := websocket.Accept(c.Writer, c.Request, opts)
	if err != nil {
		// 升级失败处理，Accept 内部通常已经写入了 HTTP 错误响应
		return
	}
	client := &Client{
		Conn:     conn,
		Uuid:     clientId,
		SendTo:   make(chan []byte, constants.CHANNEL_SIZE),
		SendBack: make(chan *MessageBack, constants.CHANNEL_SIZE),
	}
	if kafkaConfig.MessageMode == "channel" {
		s.SendClientToLogin(client)
	} else {
		//todo:kafka发送消息通知用户上线
	}
	go s.Read(c, clientId)
	go s.Write(c, clientId)
	zlog.Info("ws连接成功")

}

func (s *Server) Start(ctx *gin.Context) {
	defer func() {
		close(s.Transmit)
		close(s.Login)
		close(s.Logout)
	}()
	for {
		select {
		case client := <-s.Login:
			s.HandleLogin(client, ctx)
		case client := <-s.Logout:
			s.HandleLogout(client, ctx)
		case data := <-s.Transmit:
			handleIncomingChatMessage(s.gormDB, s.Clients, s.mutex, data)
		}
	}
	tmp := make([]int, 0)
	tmp = append(tmp, 9)

}
func (s *Server) Close() {
	close(s.Login)
	close(s.Logout)
	close(s.Transmit)
}

func (s *Server) buildChatMessageJSON(message *model.Message) ([]byte, error) {
	messageRsp := &respond.GetMessageListRespond{
		SendId:     message.SendId,
		SendName:   message.SendName,
		SendAvatar: message.SendAvatar,
		ReceiveId:  message.ReceiveId,
		Type:       message.Type,
		Content:    message.Content,
		Url:        message.Url,
		FileSize:   message.FileSize,
		FileName:   message.FileName,
		FileType:   message.FileType,
		CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	return json.Marshal(messageRsp)
}

func (s *Server) buildAVMessageJSON(message *model.Message) ([]byte, error) {
	messageRsp := &respond.AVMessageRespond{
		SendId:     message.SendId,
		SendName:   message.SendName,
		SendAvatar: message.SendAvatar,
		ReceiveId:  message.ReceiveId,
		Type:       message.Type,
		Content:    message.Content,
		Url:        message.Url,
		FileSize:   message.FileSize,
		FileName:   message.FileName,
		FileType:   message.FileType,
		CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
		AVdata:     message.AVdata,
	}
	return json.Marshal(messageRsp)
}

func (s *Server) dispatchMessage(message *model.Message, messageBack *MessageBack, echoSender bool) {
	switch message.ReceiveId[0] {
	case 'U':
		s.dispatchPrivateMessage(message, messageBack, echoSender)
	case 'G':
		s.dispatchGroupMessage(message, messageBack, echoSender)
	default:
		zlog.Warn("unsupported receive id prefix", zap.String("receiveId", message.ReceiveId))
	}
}

func (s *Server) dispatchPrivateMessage(message *model.Message, messageBack *MessageBack, echoSender bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if receiveClient, ok := s.Clients[message.ReceiveId]; ok {
		receiveClient.SendBack <- messageBack
	}
	if echoSender {
		if sendClient, ok := s.Clients[message.SendId]; ok {
			sendClient.SendBack <- messageBack
		}
	}
}

func (s *Server) dispatchGroupMessage(message *model.Message, messageBack *MessageBack, echoSender bool) {
	group := &model.GroupInfo{}
	if err := s.gormDB.Where("uuid = ?", message.ReceiveId).First(group).Error; err != nil {
		zlog.Error(err.Error())
		return
	}

	members := make([]string, 0)
	if err := json.Unmarshal(group.Members, &members); err != nil {
		zlog.Error(err.Error())
		return
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	for _, member := range members {
		if member == message.SendId {
			if echoSender {
				if sendClient, ok := s.Clients[member]; ok {
					sendClient.SendBack <- messageBack
				}
			}
			continue
		}
		if receiveClient, ok := s.Clients[member]; ok {
			receiveClient.SendBack <- messageBack
		}
	}
}

func normalizePath(path string) string {
	// 查找 "/static/" 的位置
	if path == "https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png" {
		return path
	}
	staticIndex := strings.Index(path, "/static/")
	if staticIndex < 0 {
		log.Println(path)
		zlog.Error("路径不合法")
	}
	// 返回从 "/static/" 开始的部分
	return path[staticIndex:]
}

func (s *Server) HandleLogin(client *Client, ctx *gin.Context) {
	s.mutex.Lock()
	s.Clients[client.Uuid] = client
	s.mutex.Unlock()
	zlog.Info("增加在线用户", zap.Any("uuid", client.Uuid), zap.Any("当前在线人数", len(s.Clients)))
	err := client.Conn.Write(ctx, websocket.MessageText, []byte("欢迎来到聊天室"))
	if err != nil {
		zlog.Error(err.Error())
	}
}

func (s *Server) HandleLogout(client *Client, ctx *gin.Context) {
	s.RemoveClient(client.Uuid)
	zlog.Info("用户推出登录", zap.String("uudi", client.Uuid))
	err := client.Conn.Write(ctx, websocket.MessageText, []byte("您已退出聊天室"))
	if err != nil {
		zlog.Error(err.Error())
	}
}
