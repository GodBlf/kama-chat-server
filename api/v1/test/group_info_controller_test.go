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

type getGroupMemberListControllerResp struct {
	Code    int                                  `json:"code"`
	Message string                               `json:"message"`
	Data    []*respond.GetGroupMemberListRespond `json:"data,omitempty"`
}

func newGetGroupMemberListContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/group/getGroupMemberList", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func decodeGetGroupMemberListResp(t *testing.T, body []byte) *getGroupMemberListControllerResp {
	t.Helper()
	resp := &getGroupMemberListControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func TestGroupInfoController_GetGroupMemberList_BindJSONError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	groupInfoService := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(groupInfoService)

	ctx, recorder := newGetGroupMemberListContext("{")
	controller.GetGroupMemberList(ctx)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	resp := decodeGetGroupMemberListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	assert.Nil(t, resp.Data)
	groupInfoService.AssertNotCalled(t, "GetGroupMemberList", mock.Anything)
}

func TestGroupInfoController_GetGroupMemberList_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	groupInfoService := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(groupInfoService)
	expected := []*respond.GetGroupMemberListRespond{
		{
			UserId:   "u-1",
			Nickname: "张三",
			Avatar:   "avatar-1.png",
		},
		{
			UserId:   "u-2",
			Nickname: "李四",
			Avatar:   "avatar-2.png",
		},
	}

	groupInfoService.On(
		"GetGroupMemberList",
		mock.MatchedBy(func(req *request.GetGroupMemberListRequest) bool {
			return req != nil && req.GroupId == "g-1"
		}),
	).Return("获取成功", expected, constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGetGroupMemberListContext(`{"group_id":"g-1"}`)
	controller.GetGroupMemberList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetGroupMemberListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "获取成功", resp.Message)
	assert.Equal(t, expected, resp.Data)
}
