package test

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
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

func TestUserInfoService_Register_TelephoneExists(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	req := &request.RegisterRequest{
		Telephone: "13800000000",
		Password:  "123456",
		Nickname:  "tester",
		SmsCode:   "888888",
	}

	uiDao.On("CheckTelephoneExist", req.Telephone).
		Return("该电话已存在,注册失败", constants.JsonBackRetBadRequest).
		Once()

	msg, res, ret := service.Register(req, nil)
	assert.Equal(t, "该电话已存在,注册失败", msg)
	assert.Nil(t, res)
	assert.Equal(t, constants.JsonBackRetBadRequest, ret)
	uiDao.AssertNotCalled(t, "CreateUser", mock.Anything)
}

func TestUserInfoService_Register_Success(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	req := &request.RegisterRequest{
		Telephone: "13800000000",
		Password:  "123456",
		Nickname:  "tester",
		SmsCode:   "888888",
	}
	registerResp := &respond.RegisterRespond{
		Uuid:      "u-1",
		Telephone: req.Telephone,
		Nickname:  req.Nickname,
		Avatar:    "avatar.png",
		CreatedAt: "2026.3.6",
	}

	uiDao.On("CheckTelephoneExist", req.Telephone).
		Return("", constants.JsonBackRetSuccess).
		Once()
	uiDao.On(
		"CreateUser",
		mock.MatchedBy(func(input *request.RegisterRequest) bool {
			return input != nil &&
				input.Telephone == req.Telephone &&
				input.Password == req.Password &&
				input.Nickname == req.Nickname &&
				input.SmsCode == req.SmsCode
		}),
	).Return("注册成功", registerResp, constants.JsonBackRetSuccess).Once()

	msg, res, ret := service.Register(req, nil)
	assert.Equal(t, "注册成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
	assert.Equal(t, registerResp, res)
}

func TestUserInfoService_SendSmsCode_Disabled(t *testing.T) {
	service := gorm.NewUserInfoService(nil)

	msg, ret := service.SendSmsCode("13800000000")
	assert.Equal(t, "当前环境未启用短信服务，请使用密码注册/登录", msg)
	assert.Equal(t, constants.JsonBackRetBadRequest, ret)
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

func TestUserInfoService_AbleUsers_Success(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	req := &request.AbleUsersRequest{
		UuidList: []string{"u-1", "u-2"},
	}

	uiDao.On("AbleUsers", req.UuidList).Return("启用用户成功", constants.JsonBackRetSuccess).Once()

	msg, ret := service.AbleUsers(req)
	assert.Equal(t, "启用用户成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestUserInfoService_DisableUsers_Success(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	req := &request.AbleUsersRequest{
		UuidList: []string{"u-1", "u-2"},
	}

	uiDao.On("DisableUsers", req.UuidList).Return("禁用用户成功", constants.JsonBackRetSuccess).Once()

	msg, ret := service.DisableUsers(req)
	assert.Equal(t, "禁用用户成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestUserInfoService_DeleteUsers_Success(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	req := &request.AbleUsersRequest{
		UuidList: []string{"u-1", "u-2"},
	}

	uiDao.On("DeleteUsers", req.UuidList).Return("删除用户成功", constants.JsonBackRetSuccess).Once()

	msg, ret := service.DeleteUsers(req)
	assert.Equal(t, "删除用户成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestUserInfoService_SetAdmin_Success(t *testing.T) {
	uiDao := mocks.NewUserInfoDaoInterface(t)
	service := gorm.NewUserInfoService(uiDao)
	req := &request.AbleUsersRequest{
		UuidList: []string{"u-1", "u-2"},
		IsAdmin:  1,
	}

	uiDao.On("SetAdmin", req.UuidList, req.IsAdmin).Return("设置管理员成功", constants.JsonBackRetSuccess).Once()

	msg, ret := service.SetAdmin(req)
	assert.Equal(t, "设置管理员成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}
