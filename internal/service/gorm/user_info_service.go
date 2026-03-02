package gorm

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/model"
)

type UserInfoServiceInterface interface {
}

type UserInfoService struct {
}

func NewUserInfoService() *UserInfoService {
	return &UserInfoService{}
}

func (u *UserInfoService) Login(loginReq request.LoginRequest) {
	user := &model.UserInfo{}

}
