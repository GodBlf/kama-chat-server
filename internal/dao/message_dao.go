package dao

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"

	"gorm.io/gorm"
)

type MessageDaoInterface interface {
	GetMessageList(req *request.GetMessageListRequest) (string, []*respond.GetMessageListRespond, int)
}

type MessageDao struct {
	gormDB *gorm.DB
}

func NewMessageDao(gormDB *gorm.DB) *MessageDao {
	return &MessageDao{gormDB: gormDB}
}

func (m *MessageDao) GetMessageList(req *request.GetMessageListRequest) (string, []*respond.GetMessageListRespond, int) {
	panic("implement me")
}
