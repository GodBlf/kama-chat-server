package gorm

import (
	"fmt"
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"
)

type UserInfoServiceInterface interface {
	Login(loginReq *request.LoginRequest) (string, *respond.LoginRespond, int)
}

type UserInfoService struct {
	userInfoDao dao.UserInfoDaoInterface
}

func NewUserInfoService(u dao.UserInfoDaoInterface) *UserInfoService {
	return &UserInfoService{
		userInfoDao: u,
	}
}

func (u *UserInfoService) Login(loginReq *request.LoginRequest) (string, *respond.LoginRespond, int) {

	msg, user, ret := u.userInfoDao.GetUserInfoByTelephone(loginReq)
	if ret != 0 {
		return msg, nil, ret
	}
	if user.Password != loginReq.Password {
		zlog.Error(msg)
		return "密码错误", nil, constants.JsonBackRetBadRequest
	}
	res := &respond.LoginRespond{
		Uuid:      user.Uuid,
		Nickname:  user.Nickname,
		Telephone: user.Telephone,
		Avatar:    user.Avatar,
		Email:     user.Email,
		Gender:    user.Gender,
		Birthday:  user.Birthday,
		Signature: user.Signature,
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}
	year, month, day := user.CreatedAt.Date()
	res.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)
	return "登录成功", res, constants.JsonBackRetSuccess

}
