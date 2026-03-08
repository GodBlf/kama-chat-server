package v1

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"

	"github.com/gin-gonic/gin"
)

type MessageControllerInterface interface {
	GetMessageList(c *gin.Context)
	GetGroupMessageList(c *gin.Context)
	UploadAvatar(c *gin.Context)
	UploadFile(c *gin.Context)
}
type MessageController struct {
	messageService gorm.MessageServiceInterface
}

func NewMessageController(m gorm.MessageServiceInterface) *MessageController {
	return &MessageController{
		messageService: m,
	}
}

func (m *MessageController) GetMessageList(c *gin.Context) {
	req := &request.GetMessageListRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(200,
			gin.H{
				"code":    500,
				"message": constants.SYSTEM_ERROR,
			},
		)
		return
	}
	message, messageList, ret := m.messageService.GetMessageList(req)
	JsonBack(c, message, ret, messageList)
}

func (m *MessageController) GetGroupMessageList(c *gin.Context) {
	req := &request.GetGroupMessageListRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(200,
			gin.H{
				"code":    500,
				"message": constants.SYSTEM_ERROR,
			},
		)
		return
	}
	message, messageList, ret := m.messageService.GetGroupMessageList(req)
	JsonBack(c, message, ret, messageList)
}

// 文件上传功能
func (m *MessageController) UploadAvatar(c *gin.Context) {
	message, ret := m.messageService.UploadAvatar(c)
	JsonBack(c, message, ret, nil)
}

func (m *MessageController) UploadFile(c *gin.Context) {
	file, code := m.messageService.UploadFile(c)
	JsonBack(c, file, code, nil)
}
