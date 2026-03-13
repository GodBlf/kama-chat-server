package v1

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/pkg/constants"

	"github.com/gin-gonic/gin"
)

type SessionControllerInterface interface {
	CreateSession(c *gin.Context)
	OpenSession(c *gin.Context)
	GetUserSessionList(c *gin.Context)
	GetGroupSessionList(c *gin.Context)
	DeleteSession(c *gin.Context)
	CheckOpenSessionAllowed(c *gin.Context)
}
type SessionController struct {
	sessionService gorm.SessionServiceInterface
}

func NewSessionController(sessionService gorm.SessionServiceInterface) *SessionController {
	return &SessionController{
		sessionService: sessionService,
	}
}

func (s *SessionController) CreateSession(c *gin.Context) {
	req := &request.CreateSessionRequest{}
	if err := c.BindJSON(req); err != nil {
		c.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, sessionId, ret := s.sessionService.CreateSession(req)
	JsonBack(c, message, ret, sessionId)

}

func (s *SessionController) OpenSession(c *gin.Context) {
	req := &request.OpenSessionRequest{}
	if err := c.BindJSON(req); err != nil {
		c.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, sessionId, ret := s.sessionService.OpenSession(req)
	JsonBack(c, message, ret, sessionId)
}

func (s *SessionController) GetUserSessionList(c *gin.Context) {
	req := &request.OwnlistRequest{}
	if err := c.BindJSON(req); err != nil {
		c.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, sessionList, ret := s.sessionService.GetUserSessionList(req.OwnerId)
	JsonBack(c, message, ret, sessionList)
}

func (s *SessionController) GetGroupSessionList(c *gin.Context) {
	req := &request.OwnlistRequest{}
	if err := c.BindJSON(req); err != nil {
		c.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, sessionList, ret := s.sessionService.GetGroupSessionList(req.OwnerId)
	JsonBack(c, message, ret, sessionList)
}

func (s *SessionController) DeleteSession(c *gin.Context) {
	req := &request.DeleteSessionRequest{}
	if err := c.BindJSON(req); err != nil {
		c.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := s.sessionService.DeleteSession(req)
	JsonBack(c, message, ret, nil)
}

func (s *SessionController) CheckOpenSessionAllowed(c *gin.Context) {
	req := &request.OpenSessionRequest{}
	if err := c.BindJSON(req); err != nil {
		c.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, allowed, ret := s.sessionService.CheckOpenSessionAllowed(req.SendId, req.ReceiveId)
	JsonBack(c, message, ret, allowed)
}
