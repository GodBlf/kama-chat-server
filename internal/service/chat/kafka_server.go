package chat

import (
	"fmt"
	"kama-chat-server/internal/service/kafka"
	"kama-chat-server/pkg/zlog"
	"maps"
	"sync"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type KafkaServerInterface interface {
}

type KafkaServer struct {
	Clients      map[string]*Client
	mutex        *sync.Mutex
	Login        chan *Client
	Logout       chan *Client
	gormDB       *gorm.DB
	kafkaService kafka.KafkaServiceInterface
}

func NewKafkaServer(db *gorm.DB, kafkaService *kafka.KafkaService) *KafkaServer {
	return &KafkaServer{
		Clients:      make(map[string]*Client),
		mutex:        &sync.Mutex{},
		Login:        make(chan *Client), // 设置缓冲区大小为100
		Logout:       make(chan *Client), // 设置缓冲区大小为100
		gormDB:       db,
		kafkaService: kafkaService,
	}
}

func (k *KafkaServer) Start(ctx *gin.Context) {
	if k.kafkaService == nil {
		zlog.Error("kafka service is nil")
		return
	}

	chatReader := k.kafkaService.GetChatReader()
	if chatReader == nil {
		zlog.Error("kafka chat reader is nil")
		return
	}

	server := &Server{
		Clients: k.Clients,
		mutex:   k.mutex,
		gormDB:  k.gormDB,
	}

	defer func() {
		if r := recover(); r != nil {
			zlog.Error(fmt.Sprintf("kafka server panic: %v", r))
		}
		close(k.Login)
		close(k.Logout)
	}()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				zlog.Error(fmt.Sprintf("kafka server panic: %v", r))
			}
		}()
		for {
			kafkaMessage, err := chatReader.ReadMessage(ctx)
			if err != nil {
				zlog.Error(err.Error())
				continue
			}
			handleIncomingChatMessage(k.gormDB, k.Clients, k.mutex, kafkaMessage.Value)
		}
	}()

	for {
		select {
		case client := <-k.Login:
			if client == nil {
				continue
			}
			server.HandleLogin(client, ctx)
		case client := <-k.Logout:
			if client == nil {
				continue
			}
			server.HandleLogout(client, ctx)
		}
	}
}
func (k *KafkaServer) DeleteClient(uuid string) {
	maps.DeleteFunc(k.Clients, func(uuid1 string, client *Client) bool {
		return uuid1 == uuid
	})
}

func (k *KafkaServer) Close() {
	close(k.Logout)
	close(k.Login)
}
func (k *KafkaServer) SendClientToLogin(client *Client) {
	k.mutex.Lock()
	k.Login <- client
	k.mutex.Unlock()
}

func (k *KafkaServer) SendClientToLogout(client *Client) {
	k.mutex.Lock()
	k.Logout <- client
	k.mutex.Unlock()
}

func (k *KafkaServer) RemoveClient(uuid string) {
	k.mutex.Lock()
	delete(k.Clients, uuid)
	k.mutex.Unlock()
}
