package dao

import (
	"errors"
	"fmt"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/enum/contact/contact_status_enum"
	"kama-chat-server/pkg/enum/group_info/group_status_enum"
	"kama-chat-server/pkg/enum/user_info/user_status_enum"
	"kama-chat-server/pkg/util/random"
	"kama-chat-server/pkg/zlog"
	"time"

	"github.com/samber/lo"
	"gorm.io/gorm"
)

type SessionDaoInterface interface {
	CreateSession(req *request.CreateSessionRequest) (string, string, int)
	OpenSession(req *request.OpenSessionRequest) (string, string, int)
	GetUserSessionList(ownerId string) (string, []*respond.UserSessionListRespond, int)
	GetGroupSessionList(ownerId string) (string, []*respond.GroupSessionListRespond, int)
	DeleteSession(req *request.DeleteSessionRequest) (string, int)
	CheckOpenSessionAllowed(sendId string, receiveId string) (string, bool, int)
}

type SessionDao struct {
	gormDB *gorm.DB
}

func NewSessionDao(gormDB *gorm.DB) *SessionDao {
	return &SessionDao{
		gormDB: gormDB,
	}
}
func (s *SessionDao) CreateSession(req *request.CreateSessionRequest) (string, string, int) {
	var user model.UserInfo
	if res := s.gormDB.Where("uuid = ?", req.SendId).First(&user); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, "", -1
	}
	var session model.Session
	session.Uuid = fmt.Sprintf("S%s", random.GetNowAndLenRandomString(11))
	session.SendId = req.SendId
	session.ReceiveId = req.ReceiveId
	session.CreatedAt = time.Now()
	if req.ReceiveId[0] == 'U' {
		var receiveUser model.UserInfo
		if res := s.gormDB.Where("uuid = ?", req.ReceiveId).First(&receiveUser); res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, "", -1
		}
		if receiveUser.Status == user_status_enum.DISABLE {
			zlog.Error("该用户被禁用了")
			return "该用户被禁用了", "", -2
		} else {
			session.ReceiveName = receiveUser.Nickname
			session.Avatar = receiveUser.Avatar
		}
	} else {
		var receiveGroup model.GroupInfo
		if res := s.gormDB.Where("uuid = ?", req.ReceiveId).First(&receiveGroup); res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, "", -1
		}
		if receiveGroup.Status == group_status_enum.DISABLE {
			zlog.Error("该群聊被禁用了")
			return "该群聊被禁用了", "", -2
		} else {
			session.ReceiveName = receiveGroup.Name
			session.Avatar = receiveGroup.Avatar
		}
	}

	if res := s.gormDB.Create(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, "", -1
	}

	return "会话创建成功", session.Uuid, 0

}

func (s *SessionDao) OpenSession(req *request.OpenSessionRequest) (string, string, int) {
	session := &model.Session{}
	if err := s.gormDB.Where("send_id = ? AND receive_id = ? ", req.SendId, req.ReceiveId).First(session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			zlog.Info("会话不存在，创建新会话")
			session.SendId = req.SendId
			session.ReceiveId = req.ReceiveId
			s.CreateSession(&request.CreateSessionRequest{
				SendId:    req.SendId,
				ReceiveId: req.ReceiveId,
			})
			return "会话不存在，创建新会话", session.Uuid, 0
		}
		return constants.SYSTEM_ERROR, "", -1
	}
	return "会话打开成功", session.Uuid, 0

}

func (s *SessionDao) GetUserSessionList(ownerId string) (string, []*respond.UserSessionListRespond, int) {
	sessions := make([]*model.Session, 0)
	if err := s.gormDB.Order("created_at DESC").Where("send_id = ?", ownerId).Find(&sessions).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			zlog.Info("会话列表为空")
			return "会话列表为空", []*respond.UserSessionListRespond{}, 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	ress := lo.FilterMap(sessions, func(item *model.Session, index int) (*respond.UserSessionListRespond, bool) {
		if item.ReceiveId[0] == 'U' {
			return &respond.UserSessionListRespond{
				SessionId: item.Uuid,
				Avatar:    item.Avatar,
				UserId:    item.ReceiveId,
				Username:  item.ReceiveName,
			}, true
		} else {
			return nil, false
		}
	})
	return "获取会话列表成功", ress, 0
}

func (s *SessionDao) GetGroupSessionList(ownerId string) (string, []*respond.GroupSessionListRespond, int) {
	sessions := make([]*model.Session, 0)
	if err := s.gormDB.Order("created_at DESC").Where("send_id = ?", ownerId).Find(&sessions).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			zlog.Info("会话列表为空")
			return "会话列表为空", []*respond.GroupSessionListRespond{}, 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	ress := lo.FilterMap(sessions, func(item *model.Session, index int) (*respond.GroupSessionListRespond, bool) {
		if item.ReceiveId[0] == 'G' {
			return &respond.GroupSessionListRespond{
				SessionId: item.Uuid,
				Avatar:    item.Avatar,
				GroupId:   item.ReceiveId,
				GroupName: item.ReceiveName,
			}, true
		} else {
			return nil, false
		}
	})
	//todo:redis add
	return "获取会话列表成功", ress, 0
}
func (s *SessionDao) DeleteSession(req *request.DeleteSessionRequest) (string, int) {
	session := &model.Session{}
	if err := s.gormDB.Where("uuid = ?", req.SessionId).First(session).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	da := gorm.DeletedAt{
		Time:  time.Now(),
		Valid: true,
	}
	session.DeletedAt = da
	if err := s.gormDB.Save(session).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "会话删除成功", 0

}

func (s *SessionDao) CheckOpenSessionAllowed(sendId string, receiveId string) (string, bool, int) {
	contact := &model.UserContact{}
	err := s.gormDB.Where("user_id = ? AND contact_id = ?", sendId, receiveId).First(contact).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			zlog.Info("未找到联系人关系，允许打开会话")
			return "未找到联系人关系，允许打开会话", true, 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, false, -1
	}
	if contact.Status == contact_status_enum.BE_BLACK {
		zlog.Info("你已被对方拉黑，无法打开会话")
		return "你已被对方拉黑，无法打开会话", false, -2
	} else if contact.Status == contact_status_enum.BLACK {
		zlog.Info("你已拉黑对方，无法打开会话")
		return "你已拉黑对方，无法打开会话", false, -2
	}
	if receiveId[0] == 'U' {
		user := &model.UserInfo{}
		err := s.gormDB.Where("uuid = ?", receiveId).First(user).Error
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, false, -1
		}
		if user.Status == user_status_enum.DISABLE {
			zlog.Info("对方用户已被禁用，无法打开会话")
			return "对方用户已被禁用，无法打开会话", false, -2
		}
	} else {
		group := &model.GroupInfo{}
		err := s.gormDB.Where("uuid = ?", receiveId).First(group).Error
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, false, -1
		}
		if group.Status == group_status_enum.DISABLE {
			zlog.Info("对方群聊已被禁用，无法打开会话")
			return "对方群聊已被禁用，无法打开会话", false, -2
		}
	}
	return "可以打开会话", true, 0

}
