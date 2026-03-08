package gorm

import (
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
)

type MessageServiceInterface interface {
	GetMessageList(req *request.GetMessageListRequest) (string, []*respond.GetMessageListRespond, int)
	GetGroupMessageList(req *request.GetGroupMessageListRequest) (string, []*respond.GetGroupMessageListRespond, int)
}

type MessageService struct {
	MessageDao dao.MessageDaoInterface
}

func NewMessageService(messageDao dao.MessageDaoInterface) *MessageService {
	return &MessageService{MessageDao: messageDao}
}

func (m *MessageService) GetMessageList(req *request.GetMessageListRequest) (string, []*respond.GetMessageListRespond, int) {
	return m.MessageDao.GetMessageList(req)
}

func (m *MessageService) GetGroupMessageList(req *request.GetGroupMessageListRequest) (string, []*respond.GetGroupMessageListRespond, int) {
	return m.MessageDao.GetGroupMessageList(req.GroupId)
}
