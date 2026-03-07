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
	}
	message, messageList, ret := m.messageService.GetMessageList(req)
	JsonBack(c, message, ret, messageList)
}
