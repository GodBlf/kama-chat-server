package dao

import (
	"errors"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"

	"gorm.io/gorm"
)

type UserInfoDaoInterface interface {
	GetUserInfoByTelephone(req *request.LoginRequest) (string, *model.UserInfo, int)
}

type UserInfoDao struct {
	gormDB *gorm.DB
}

func NewUserInfoDao(g *gorm.DB) *UserInfoDao {
	return &UserInfoDao{gormDB: g}
}

func (u *UserInfoDao) GetUserInfoByTelephone(req *request.LoginRequest) (string, *model.UserInfo, int) {
	user := &model.UserInfo{}
	err := u.gormDB.First(user, "telephone = ?", req.Telephone).Error
	if err != nil {
		ok := errors.Is(err, gorm.ErrRecordNotFound)
		if ok {
			zlog.Error("用户不存在,请注册")
			return "用户不存在,请注册", nil, constants.JsonBackRetBadRequest
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, constants.JsonBackRetFailure
	}
	return "", user, constants.JsonBackRetSuccess
}
