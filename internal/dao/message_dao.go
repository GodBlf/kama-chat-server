package dao

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"

	"gorm.io/gorm"
)

type MessageDaoInterface interface {
	GetMessageList(req *request.GetMessageListRequest) (string, []*respond.GetMessageListRespond, int)
	GetGroupMessageList(groupId string) (string, []*respond.GetGroupMessageListRespond, int)
}

type MessageDao struct {
	gormDB *gorm.DB
}

func NewMessageDao(gormDB *gorm.DB) *MessageDao {
	return &MessageDao{gormDB: gormDB}

}

func (m *MessageDao) GetMessageList(req *request.GetMessageListRequest) (string, []*respond.GetMessageListRespond, int) {
	reslist := make([]*respond.GetMessageListRespond, 0)
	msgs := make([]*model.Message, 0)
	err := m.gormDB.Where(
		`
		(send_id = ? AND receive_id = ?) OR (send_id = ? AND receive_id = ?)
`, req.UserOneId, req.UserTwoId, req.UserTwoId, req.UserOneId,
	).Order("created_at ASC").Find(&msgs).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	for _, msg := range msgs {
		reslist = append(reslist, &respond.GetMessageListRespond{
			SendId:     msg.SendId,
			SendName:   msg.SendName,
			SendAvatar: msg.SendAvatar,
			ReceiveId:  msg.ReceiveId,
			Content:    msg.Content,
			Url:        msg.Url,
			Type:       msg.Type,
			FileType:   msg.FileType,
			FileName:   msg.FileName,
			FileSize:   msg.FileSize,
			CreatedAt:  msg.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return "获取聊天记录成功", reslist, 0
}

func (m *MessageDao) GetGroupMessageList(groupId string) (string, []*respond.GetGroupMessageListRespond, int) {
	msgs := make([]*model.Message, 0)
	err := m.gormDB.Where("receive_id = ?", groupId).Order("created_at ASC").Find(&msgs).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	res := make([]*respond.GetGroupMessageListRespond, 0)
	for _, msg := range msgs {
		res = append(res, &respond.GetGroupMessageListRespond{
			SendId:     msg.SendId,
			SendName:   msg.SendName,
			SendAvatar: msg.SendAvatar,
			ReceiveId:  msg.ReceiveId,
			Content:    msg.Content,
			Url:        msg.Url,
			Type:       msg.Type,
			FileType:   msg.FileType,
			FileName:   msg.FileName,
			FileSize:   msg.FileSize,
			CreatedAt:  msg.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return "获取群聊记录成功", res, 0

}
