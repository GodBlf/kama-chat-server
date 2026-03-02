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

func newLoginContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/login", strings.NewReader(body))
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
