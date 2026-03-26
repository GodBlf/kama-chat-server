package gorm

import (
	"fmt"
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"

	"github.com/gin-gonic/gin"
)

//go:generate mockgen -source=user_info_service.go -destination=../mock/user_info_service_mock.go -package=mock
type UserInfoServiceInterface interface {
	Login(loginReq *request.LoginRequest) (string, *respond.LoginRespond, int)
	Register(req *request.RegisterRequest, ctx *gin.Context) (string, *respond.RegisterRespond, int)
	SendSmsCode(telephone string) (string, int)
	UpdateUserInfo(req *request.UpdateUserInfoRequest) (string, int)
	GetUserInfo(uuid string) (string, *respond.GetUserInfoRespond, int)
	GetUserInfoList(req *request.GetUserInfoListRequest) (string, []*respond.GetUserListRespond, int)
	VerificationCode(telephone string) (string, int)
	AbleUsers(req *request.AbleUsersRequest) (string, int)
	DisableUsers(req *request.AbleUsersRequest) (string, int)
	DeleteUsers(req *request.AbleUsersRequest) (string, int)
	SetAdmin(req *request.AbleUsersRequest) (string, int)
}

type UserInfoService struct {
	userInfoDao dao.UserInfoDaoInterface
}

func NewUserInfoService(u dao.UserInfoDaoInterface) *UserInfoService {
	return &UserInfoService{
		userInfoDao: u,
	}
}

func (u *UserInfoService) Register(req *request.RegisterRequest, _ *gin.Context) (string, *respond.RegisterRespond, int) {
	msg, ret := u.userInfoDao.CheckTelephoneExist(req.Telephone)
	if ret != 0 {
		return msg, nil, ret
	}
	return u.userInfoDao.CreateUser(req)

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

func (u *UserInfoService) SendSmsCode(telephone string) (string, int) {
	return u.VerificationCode(telephone)
}

func (u *UserInfoService) VerificationCode(_ string) (string, int) {
	return "当前环境未启用短信服务，请使用密码注册/登录", constants.JsonBackRetBadRequest
}

func (u *UserInfoService) UpdateUserInfo(req *request.UpdateUserInfoRequest) (string, int) {
	info, code := u.userInfoDao.UpdateUserInfo(req)
	return info, code
}
func (u *UserInfoService) GetUserInfo(uuid string) (string, *respond.GetUserInfoRespond, int) {
	return u.userInfoDao.GetUserInfoByUuid(uuid)
}

func (u *UserInfoService) GetUserInfoList(req *request.GetUserInfoListRequest) (string, []*respond.GetUserListRespond, int) {
	return u.userInfoDao.GetUserInfoList(req)
}

func (u *UserInfoService) AbleUsers(req *request.AbleUsersRequest) (string, int) {
	return u.userInfoDao.AbleUsers(req.UuidList)
}

func (u *UserInfoService) DisableUsers(req *request.AbleUsersRequest) (string, int) {
	return u.userInfoDao.DisableUsers(req.UuidList)
}

func (u *UserInfoService) DeleteUsers(req *request.AbleUsersRequest) (string, int) {
	return u.userInfoDao.DeleteUsers(req.UuidList)
}

func (u *UserInfoService) SetAdmin(req *request.AbleUsersRequest) (string, int) {
	return u.userInfoDao.SetAdmin(req.UuidList, req.IsAdmin)
}
