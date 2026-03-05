package test

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/model"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/mocks"
	"kama-chat-server/pkg/constants"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserInfoService_Login_DaoReturnError(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	loginReq := &request.LoginRequest{
		Telephone: "13800000000",
		Password:  "123456",
	}

	uiDao.On(
		"GetUserInfoByTelephone",
		mock.MatchedBy(func(req *request.LoginRequest) bool {
			return req != nil && req.Telephone == loginReq.Telephone && req.Password == loginReq.Password
		}),
	).Return("用户不存在,请注册", nil, constants.JsonBackRetBadRequest).Once()

	msg, user, ret := service.Login(loginReq)
	assert.Equal(t, "用户不存在,请注册", msg)
	assert.Nil(t, user)
	assert.Equal(t, constants.JsonBackRetBadRequest, ret)
}

func TestUserInfoService_Login_PasswordNotMatch(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	loginReq := &request.LoginRequest{
		Telephone: "13800000000",
		Password:  "wrong-password",
	}

	uiDao.On(
		"GetUserInfoByTelephone",
		mock.MatchedBy(func(req *request.LoginRequest) bool {
			return req != nil && req.Telephone == loginReq.Telephone && req.Password == loginReq.Password
		}),
	).Return(
		"",
		&model.UserInfo{
			Uuid:      "u-1",
			Nickname:  "tester",
			Telephone: "13800000000",
			Password:  "correct-password",
		},
		constants.JsonBackRetSuccess,
	).Once()

	msg, user, ret := service.Login(loginReq)
	assert.Equal(t, "密码错误", msg)
	assert.Nil(t, user)
	assert.Equal(t, constants.JsonBackRetBadRequest, ret)
}

func TestUserInfoService_Login_Success(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	loginReq := &request.LoginRequest{
		Telephone: "13800000000",
		Password:  "123456",
	}

	createdAt := time.Date(2026, time.March, 2, 11, 30, 0, 0, time.Local)
	userInfo := &model.UserInfo{
		Uuid:      "u-1",
		Nickname:  "tester",
		Telephone: "13800000000",
		Avatar:    "avatar.png",
		Email:     "tester@example.com",
		Gender:    0,
		Birthday:  "20000101",
		Signature: "hello",
		Password:  "123456",
		CreatedAt: createdAt,
		IsAdmin:   1,
		Status:    0,
	}

	uiDao.On(
		"GetUserInfoByTelephone",
		mock.MatchedBy(func(req *request.LoginRequest) bool {
			return req != nil && req.Telephone == loginReq.Telephone && req.Password == loginReq.Password
		}),
	).Return("", userInfo, constants.JsonBackRetSuccess).Once()

	msg, res, ret := service.Login(loginReq)
	assert.Equal(t, "登录成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
	assert.NotNil(t, res)
	assert.Equal(t, userInfo.Uuid, res.Uuid)
	assert.Equal(t, userInfo.Nickname, res.Nickname)
	assert.Equal(t, userInfo.Telephone, res.Telephone)
	assert.Equal(t, userInfo.Avatar, res.Avatar)
	assert.Equal(t, userInfo.Email, res.Email)
	assert.Equal(t, userInfo.Gender, res.Gender)
	assert.Equal(t, userInfo.Birthday, res.Birthday)
	assert.Equal(t, userInfo.Signature, res.Signature)
	assert.Equal(t, userInfo.IsAdmin, res.IsAdmin)
	assert.Equal(t, userInfo.Status, res.Status)
	assert.Equal(t, "2026.3.2", res.CreatedAt)
}

func TestUserInfoService_UpdateUserInfo_Success(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	req := &request.UpdateUserInfoRequest{
		Uuid:      "u-1",
		Nickname:  "new-name",
		Signature: "new-signature",
	}

	uiDao.On(
		"UpdateUserInfo",
		mock.MatchedBy(func(input *request.UpdateUserInfoRequest) bool {
			return input != nil &&
				input.Uuid == req.Uuid &&
				input.Nickname == req.Nickname &&
				input.Signature == req.Signature
		}),
	).Return("修改用户信息成功", 0).Once()

	msg, ret := service.UpdateUserInfo(req)
	assert.Equal(t, "修改用户信息成功", msg)
	assert.Equal(t, 0, ret)
}

func TestUserInfoService_UpdateUserInfo_Failure(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	req := &request.UpdateUserInfoRequest{
		Uuid: "not-exist",
	}

	uiDao.On(
		"UpdateUserInfo",
		mock.MatchedBy(func(input *request.UpdateUserInfoRequest) bool {
			return input != nil && input.Uuid == req.Uuid
		}),
	).Return(constants.SYSTEM_ERROR, -1).Once()

	msg, ret := service.UpdateUserInfo(req)
	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Equal(t, -1, ret)
}
