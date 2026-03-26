package test

import (
	"encoding/json"
	v1 "kama-chat-server/api/v1"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/mocks"
	"kama-chat-server/pkg/constants"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type loginControllerResp struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Data    *respond.LoginRespond `json:"data,omitempty"`
}

type registerControllerResp struct {
	Code    int                      `json:"code"`
	Message string                   `json:"message"`
	Data    *respond.RegisterRespond `json:"data,omitempty"`
}

type baseControllerResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func newLoginContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func newRegisterContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func newSendSmsCodeContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/sendSmsCode", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func decodeLoginResp(t *testing.T, body []byte) *loginControllerResp {
	t.Helper()
	resp := &loginControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func decodeRegisterResp(t *testing.T, body []byte) *registerControllerResp {
	t.Helper()
	resp := &registerControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func newUpdateUserInfoContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/updateUserInfo", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func newUserInfoContext(path string, body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func decodeBaseResp(t *testing.T, body []byte) *baseControllerResp {
	t.Helper()
	resp := &baseControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func TestUserInfoController_Login_BindJSONError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ctx, recorder := newLoginContext("{")
	controller.Login(ctx)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	resp := decodeLoginResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	assert.Nil(t, resp.Data)
	ui.AssertNotCalled(t, "Login", mock.Anything)
}

func TestUserInfoController_Login_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	loginResp := &respond.LoginRespond{
		Uuid:      "u-1",
		Nickname:  "tester",
		Telephone: "13800000000",
	}
	ui.On(
		"Login",
		mock.MatchedBy(func(req *request.LoginRequest) bool {
			return req != nil && req.Telephone == "13800000000" && req.Password == "123456"
		}),
	).Return("ok", loginResp, constants.JsonBackRetSuccess).Once()

	ctx, recorder := newLoginContext(`{"telephone":"13800000000","password":"123456"}`)
	controller.Login(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeLoginResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "ok", resp.Message)
	assert.Equal(t, loginResp, resp.Data)
}

func TestUserInfoController_Login_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"Login",
		mock.MatchedBy(func(req *request.LoginRequest) bool {
			return req != nil && req.Telephone == "13800000000" && req.Password == "bad"
		}),
	).Return("bad request", nil, constants.JsonBackRetBadRequest).Once()

	ctx, recorder := newLoginContext(`{"telephone":"13800000000","password":"bad"}`)
	controller.Login(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeLoginResp(t, recorder.Body.Bytes())
	assert.Equal(t, 400, resp.Code)
	assert.Equal(t, "bad request", resp.Message)
	assert.Nil(t, resp.Data)
}

func TestUserInfoController_Login_Failure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"Login",
		mock.MatchedBy(func(req *request.LoginRequest) bool {
			return req != nil && req.Telephone == "13800000000" && req.Password == "error"
		}),
	).Return("db failure", nil, constants.JsonBackRetFailure).Once()

	ctx, recorder := newLoginContext(`{"telephone":"13800000000","password":"error"}`)
	controller.Login(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeLoginResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, "db failure", resp.Message)
	assert.Nil(t, resp.Data)
}

func TestUserInfoController_Register_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	registerResp := &respond.RegisterRespond{
		Uuid:      "u-1",
		Telephone: "13800000000",
		Nickname:  "tester",
	}
	ui.On(
		"Register",
		mock.MatchedBy(func(req *request.RegisterRequest) bool {
			return req != nil &&
				req.Telephone == "13800000000" &&
				req.Password == "123456" &&
				req.Nickname == "tester" &&
				req.SmsCode == "888888"
		}),
		mock.Anything,
	).Return("注册成功", registerResp, constants.JsonBackRetSuccess).Once()

	ctx, recorder := newRegisterContext(`{"telephone":"13800000000","password":"123456","nickname":"tester","sms_code":"888888"}`)
	controller.Register(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeRegisterResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "注册成功", resp.Message)
	assert.Equal(t, registerResp, resp.Data)
}

func TestUserInfoController_SendSmsCode_BindJSONError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ctx, recorder := newSendSmsCodeContext("{")
	controller.SendSmsCode(ctx)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	ui.AssertNotCalled(t, "SendSmsCode", mock.Anything)
}

func TestUserInfoController_SendSmsCode_Disabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On("SendSmsCode", "13800000000").
		Return("当前环境未启用短信服务，请使用密码注册/登录", constants.JsonBackRetBadRequest).
		Once()

	ctx, recorder := newSendSmsCodeContext(`{"telephone":"13800000000"}`)
	controller.SendSmsCode(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 400, resp.Code)
	assert.Equal(t, "当前环境未启用短信服务，请使用密码注册/登录", resp.Message)
}

func TestUserInfoController_UpdateUserInfo_BindJSONError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ctx, recorder := newUpdateUserInfoContext("{")
	controller.UpdateUserInfo(ctx)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	ui.AssertNotCalled(t, "UpdateUserInfo", mock.Anything)
}

func TestUserInfoController_UpdateUserInfo_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"UpdateUserInfo",
		mock.MatchedBy(func(req *request.UpdateUserInfoRequest) bool {
			return req != nil &&
				req.Uuid == "u-1" &&
				req.Nickname == "new-name" &&
				req.Email == "new@example.com"
		}),
	).Return("修改用户信息成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newUpdateUserInfoContext(`{"uuid":"u-1","nickname":"new-name","email":"new@example.com"}`)
	controller.UpdateUserInfo(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "修改用户信息成功", resp.Message)
}

func TestUserInfoController_UpdateUserInfo_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"UpdateUserInfo",
		mock.MatchedBy(func(req *request.UpdateUserInfoRequest) bool {
			return req != nil && req.Uuid == "u-1" && req.Email == "bad-email"
		}),
	).Return("参数错误", constants.JsonBackRetBadRequest).Once()

	ctx, recorder := newUpdateUserInfoContext(`{"uuid":"u-1","email":"bad-email"}`)
	controller.UpdateUserInfo(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 400, resp.Code)
	assert.Equal(t, "参数错误", resp.Message)
}

func TestUserInfoController_UpdateUserInfo_Failure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"UpdateUserInfo",
		mock.MatchedBy(func(req *request.UpdateUserInfoRequest) bool {
			return req != nil && req.Uuid == "u-1" && req.Signature == "boom"
		}),
	).Return(constants.SYSTEM_ERROR, constants.JsonBackRetFailure).Once()

	ctx, recorder := newUpdateUserInfoContext(`{"uuid":"u-1","signature":"boom"}`)
	controller.UpdateUserInfo(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
}

func TestUserInfoController_AbleUsers_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"AbleUsers",
		mock.MatchedBy(func(req *request.AbleUsersRequest) bool {
			return req != nil && assert.ObjectsAreEqual([]string{"u-1", "u-2"}, req.UuidList)
		}),
	).Return("启用用户成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newUserInfoContext("/api/v1/user/ableUsers", `{"uuid_list":["u-1","u-2"]}`)
	controller.AbleUsers(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "启用用户成功", resp.Message)
}

func TestUserInfoController_DisableUsers_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"DisableUsers",
		mock.MatchedBy(func(req *request.AbleUsersRequest) bool {
			return req != nil && assert.ObjectsAreEqual([]string{"u-1", "u-2"}, req.UuidList)
		}),
	).Return("禁用用户成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newUserInfoContext("/api/v1/user/disableUsers", `{"uuid_list":["u-1","u-2"]}`)
	controller.DisableUsers(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "禁用用户成功", resp.Message)
}

func TestUserInfoController_DeleteUsers_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"DeleteUsers",
		mock.MatchedBy(func(req *request.AbleUsersRequest) bool {
			return req != nil && assert.ObjectsAreEqual([]string{"u-1", "u-2"}, req.UuidList)
		}),
	).Return("删除用户成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newUserInfoContext("/api/v1/user/deleteUsers", `{"uuid_list":["u-1","u-2"]}`)
	controller.DeleteUsers(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "删除用户成功", resp.Message)
}

func TestUserInfoController_SetAdmin_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ui := mocks.NewUserInfoServiceInterface(t)
	controller := v1.NewUserInfoController(ui)

	ui.On(
		"SetAdmin",
		mock.MatchedBy(func(req *request.AbleUsersRequest) bool {
			return req != nil &&
				req.IsAdmin == 1 &&
				assert.ObjectsAreEqual([]string{"u-1", "u-2"}, req.UuidList)
		}),
	).Return("设置管理员成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newUserInfoContext("/api/v1/user/setAdmin", `{"uuid_list":["u-1","u-2"],"is_admin":1}`)
	controller.SetAdmin(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "设置管理员成功", resp.Message)
}
