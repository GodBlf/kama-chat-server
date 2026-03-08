package test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	v1 "kama-chat-server/api/v1"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/mocks"
	"kama-chat-server/pkg/constants"
)

type getMessageListControllerResp struct {
	Code    int                              `json:"code"`
	Message string                           `json:"message"`
	Data    []*respond.GetMessageListRespond `json:"data,omitempty"`
}

type getGroupMessageListControllerResp struct {
	Code    int                                   `json:"code"`
	Message string                                `json:"message"`
	Data    []*respond.GetGroupMessageListRespond `json:"data,omitempty"`
}

func newGetMessageListContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/message/getMessageList", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func newGetGroupMessageListContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/message/getGroupMessageList", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func newMessageUploadContext(path string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, path, nil)
	return ctx, recorder
}

func decodeGetMessageListResp(t *testing.T, body []byte) *getMessageListControllerResp {
	t.Helper()
	resp := &getMessageListControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func decodeGetGroupMessageListResp(t *testing.T, body []byte) *getGroupMessageListControllerResp {
	t.Helper()
	resp := &getGroupMessageListControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func TestMessageController_GetMessageList_BindJSONError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	ctx, recorder := newGetMessageListContext("{")
	controller.GetMessageList(ctx)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	resp := decodeGetMessageListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	assert.Nil(t, resp.Data)
	messageService.AssertNotCalled(t, "GetMessageList", mock.Anything)
}

func TestMessageController_GetMessageList_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)
	expected := []*respond.GetMessageListRespond{{
		SendId:    "u-1",
		ReceiveId: "u-2",
		Content:   "hello",
	}}

	messageService.On(
		"GetMessageList",
		mock.MatchedBy(func(req *request.GetMessageListRequest) bool {
			return req != nil && req.UserOneId == "u-1" && req.UserTwoId == "u-2"
		}),
	).Return("获取聊天记录成功", expected, constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGetMessageListContext(`{"user_one_id":"u-1","user_two_id":"u-2"}`)
	controller.GetMessageList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetMessageListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "获取聊天记录成功", resp.Message)
	assert.Equal(t, expected, resp.Data)
}

func TestMessageController_GetMessageList_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	messageService.On(
		"GetMessageList",
		mock.MatchedBy(func(req *request.GetMessageListRequest) bool {
			return req != nil && req.UserOneId == "u-1" && req.UserTwoId == "u-2"
		}),
	).Return("参数错误", nil, constants.JsonBackRetBadRequest).Once()

	ctx, recorder := newGetMessageListContext(`{"user_one_id":"u-1","user_two_id":"u-2"}`)
	controller.GetMessageList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetMessageListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 400, resp.Code)
	assert.Equal(t, "参数错误", resp.Message)
	assert.Nil(t, resp.Data)
}

func TestMessageController_GetMessageList_Failure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	messageService.On(
		"GetMessageList",
		mock.MatchedBy(func(req *request.GetMessageListRequest) bool {
			return req != nil && req.UserOneId == "u-1" && req.UserTwoId == "u-2"
		}),
	).Return(constants.SYSTEM_ERROR, nil, constants.JsonBackRetFailure).Once()

	ctx, recorder := newGetMessageListContext(`{"user_one_id":"u-1","user_two_id":"u-2"}`)
	controller.GetMessageList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetMessageListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	assert.Nil(t, resp.Data)
}

func TestMessageController_GetGroupMessageList_BindJSONError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	ctx, recorder := newGetGroupMessageListContext("{")
	controller.GetGroupMessageList(ctx)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	resp := decodeGetGroupMessageListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	assert.Nil(t, resp.Data)
	messageService.AssertNotCalled(t, "GetGroupMessageList", mock.Anything)
}

func TestMessageController_GetGroupMessageList_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)
	expected := []*respond.GetGroupMessageListRespond{{
		SendId:    "u-1",
		ReceiveId: "g-1",
		Content:   "group hello",
	}}

	messageService.On(
		"GetGroupMessageList",
		mock.MatchedBy(func(req *request.GetGroupMessageListRequest) bool {
			return req != nil && req.GroupId == "g-1"
		}),
	).Return("获取群聊记录成功", expected, constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGetGroupMessageListContext(`{"group_id":"g-1"}`)
	controller.GetGroupMessageList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetGroupMessageListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "获取群聊记录成功", resp.Message)
	assert.Equal(t, expected, resp.Data)
}

func TestMessageController_GetGroupMessageList_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	messageService.On(
		"GetGroupMessageList",
		mock.MatchedBy(func(req *request.GetGroupMessageListRequest) bool {
			return req != nil && req.GroupId == "g-1"
		}),
	).Return("参数错误", nil, constants.JsonBackRetBadRequest).Once()

	ctx, recorder := newGetGroupMessageListContext(`{"group_id":"g-1"}`)
	controller.GetGroupMessageList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetGroupMessageListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 400, resp.Code)
	assert.Equal(t, "参数错误", resp.Message)
	assert.Nil(t, resp.Data)
}

func TestMessageController_GetGroupMessageList_Failure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	messageService.On(
		"GetGroupMessageList",
		mock.MatchedBy(func(req *request.GetGroupMessageListRequest) bool {
			return req != nil && req.GroupId == "g-1"
		}),
	).Return(constants.SYSTEM_ERROR, nil, constants.JsonBackRetFailure).Once()

	ctx, recorder := newGetGroupMessageListContext(`{"group_id":"g-1"}`)
	controller.GetGroupMessageList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetGroupMessageListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	assert.Nil(t, resp.Data)
}

func TestMessageController_UploadAvatar_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	messageService.On("UploadAvatar", mock.Anything).Return("上传成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newMessageUploadContext("/api/v1/message/uploadAvatar")
	controller.UploadAvatar(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "上传成功", resp.Message)
}

func TestMessageController_UploadAvatar_Failure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	messageService.On("UploadAvatar", mock.Anything).Return(constants.SYSTEM_ERROR, constants.JsonBackRetFailure).Once()

	ctx, recorder := newMessageUploadContext("/api/v1/message/uploadAvatar")
	controller.UploadAvatar(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
}

func TestMessageController_UploadFile_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	messageService.On("UploadFile", mock.Anything).Return("上传成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newMessageUploadContext("/api/v1/message/uploadFile")
	controller.UploadFile(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "上传成功", resp.Message)
}

func TestMessageController_UploadFile_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	messageService := mocks.NewMessageServiceInterface(t)
	controller := v1.NewMessageController(messageService)

	messageService.On("UploadFile", mock.Anything).Return("参数错误", constants.JsonBackRetBadRequest).Once()

	ctx, recorder := newMessageUploadContext("/api/v1/message/uploadFile")
	controller.UploadFile(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 400, resp.Code)
	assert.Equal(t, "参数错误", resp.Message)
}
