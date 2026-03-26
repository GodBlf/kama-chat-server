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

type loadMyGroupControllerResp struct {
	Code    int                          `json:"code"`
	Message string                       `json:"message"`
	Data    []respond.LoadMyGroupRespond `json:"data,omitempty"`
}

type checkGroupAddModeControllerResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    int8   `json:"data,omitempty"`
}

type getGroupInfoControllerResp struct {
	Code    int                          `json:"code"`
	Message string                       `json:"message"`
	Data    *respond.GetGroupInfoRespond `json:"data,omitempty"`
}

type getGroupInfoListControllerResp struct {
	Code    int                           `json:"code"`
	Message string                        `json:"message"`
	Data    []respond.GetGroupListRespond `json:"data,omitempty"`
}

type getGroupMemberListControllerResp struct {
	Code    int                                  `json:"code"`
	Message string                               `json:"message"`
	Data    []*respond.GetGroupMemberListRespond `json:"data,omitempty"`
}

func newGroupInfoContext(path string, body string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func decodeLoadMyGroupResp(t *testing.T, body []byte) *loadMyGroupControllerResp {
	t.Helper()
	resp := &loadMyGroupControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func decodeCheckGroupAddModeResp(t *testing.T, body []byte) *checkGroupAddModeControllerResp {
	t.Helper()
	resp := &checkGroupAddModeControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func decodeGetGroupInfoResp(t *testing.T, body []byte) *getGroupInfoControllerResp {
	t.Helper()
	resp := &getGroupInfoControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func decodeGetGroupInfoListResp(t *testing.T, body []byte) *getGroupInfoListControllerResp {
	t.Helper()
	resp := &getGroupInfoListControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func decodeGetGroupMemberListResp(t *testing.T, body []byte) *getGroupMemberListControllerResp {
	t.Helper()
	resp := &getGroupMemberListControllerResp{}
	err := json.Unmarshal(body, resp)
	assert.NoError(t, err)
	return resp
}

func TestGroupInfoController_BindJSONError_WithErrorBody(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name   string
		path   string
		call   func(*v1.GroupInfoController, *gin.Context)
		assert func(*testing.T, *mocks.GroupInfoServiceInterface)
	}{
		{
			name: "CreateGroup",
			path: "/api/v1/group/createGroup",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.CreateGroup(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "CreateGroup", mock.Anything)
			},
		},
		{
			name: "EnterGroupDirectory",
			path: "/api/v1/group/enterGroupDirectory",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.EnterGroupDirectory(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "EnterGroupDirectly", mock.Anything)
			},
		},
		{
			name: "LeaveGroup",
			path: "/api/v1/group/leaveGroup",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.LeaveGroup(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "LeaveGroup", mock.Anything)
			},
		},
		{
			name: "DismissGroup",
			path: "/api/v1/group/dismissGroup",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.DismissGroup(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "DismissGroup", mock.Anything)
			},
		},
		{
			name: "GetGroupInfo",
			path: "/api/v1/group/getGroupInfo",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.GetGroupInfo(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "GetGroupInfo", mock.Anything)
			},
		},
		{
			name: "UpdateGroupInfo",
			path: "/api/v1/group/updateGroupInfo",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.UpdateGroupInfo(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "UpdateGroupInfo", mock.Anything)
			},
		},
		{
			name: "GetGroupMemberList",
			path: "/api/v1/group/getGroupMemberList",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.GetGroupMemberList(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "GetGroupMemberList", mock.Anything)
			},
		},
		{
			name: "RemoveGroupMembers",
			path: "/api/v1/group/removeGroupMembers",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.RemoveGroupMembers(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "RemoveGroupMembers", mock.Anything)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			service := mocks.NewGroupInfoServiceInterface(t)
			controller := v1.NewGroupInfoController(service)

			ctx, recorder := newGroupInfoContext(tc.path, "{")
			tc.call(controller, ctx)

			assert.Equal(t, http.StatusBadRequest, recorder.Code)
			resp := decodeBaseResp(t, recorder.Body.Bytes())
			assert.Equal(t, 500, resp.Code)
			assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
			tc.assert(t, service)
		})
	}
}

func TestGroupInfoController_BindJSONError_WithoutErrorBody(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name   string
		path   string
		call   func(*v1.GroupInfoController, *gin.Context)
		assert func(*testing.T, *mocks.GroupInfoServiceInterface)
	}{
		{
			name: "LoadMyGroup",
			path: "/api/v1/group/loadMyGroup",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.LoadMyGroup(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "LoadMyGroup", mock.Anything)
			},
		},
		{
			name: "CheckGroupAddMode",
			path: "/api/v1/group/checkGroupAddMode",
			call: func(controller *v1.GroupInfoController, ctx *gin.Context) {
				controller.CheckGroupAddMode(ctx)
			},
			assert: func(t *testing.T, service *mocks.GroupInfoServiceInterface) {
				service.AssertNotCalled(t, "CheckGroupAddMode", mock.Anything)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			service := mocks.NewGroupInfoServiceInterface(t)
			controller := v1.NewGroupInfoController(service)

			ctx, recorder := newGroupInfoContext(tc.path, "{")
			tc.call(controller, ctx)

			assert.Equal(t, http.StatusBadRequest, recorder.Code)
			tc.assert(t, service)
		})
	}
}

func TestGroupInfoController_CreateGroup_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"CreateGroup",
		mock.MatchedBy(func(req *request.CreateGroupRequest) bool {
			return req != nil &&
				req.OwnerId == "u-1" &&
				req.Name == "Go Study" &&
				req.Notice == "welcome" &&
				req.AddMode == 1 &&
				req.Avatar == "group.png"
		}),
	).Return("创建群聊成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext(
		"/api/v1/group/createGroup",
		`{"owner_id":"u-1","name":"Go Study","notice":"welcome","add_mode":1,"avatar":"group.png"}`,
	)
	controller.CreateGroup(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "创建群聊成功", resp.Message)
}

func TestGroupInfoController_LoadMyGroup_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	expected := []respond.LoadMyGroupRespond{
		{GroupId: "g-1", GroupName: "后端组", Avatar: "g1.png"},
		{GroupId: "g-2", GroupName: "前端组", Avatar: "g2.png"},
	}
	service.On("LoadMyGroup", "u-1").Return("获取群组列表成功", expected, constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/loadMyGroup", `{"owner_id":"u-1"}`)
	controller.LoadMyGroup(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeLoadMyGroupResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "获取群组列表成功", resp.Message)
	assert.Equal(t, expected, resp.Data)
}

func TestGroupInfoController_CheckGroupAddMode_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"CheckGroupAddMode",
		mock.MatchedBy(func(req *request.CheckGroupAddModeRequest) bool {
			return req != nil && req.GroupId == "g-1"
		}),
	).Return("获取加群方式成功", int8(2), constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/checkGroupAddMode", `{"group_id":"g-1"}`)
	controller.CheckGroupAddMode(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeCheckGroupAddModeResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "获取加群方式成功", resp.Message)
	assert.Equal(t, int8(2), resp.Data)
}

func TestGroupInfoController_EnterGroupDirectory_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"EnterGroupDirectly",
		mock.MatchedBy(func(req *request.EnterGroupDirectlyRequest) bool {
			return req != nil && req.OwnerId == "u-1" && req.ContactId == "g-1"
		}),
	).Return("加入群聊成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/enterGroupDirectory", `{"owner_id":"u-1","contact_id":"g-1"}`)
	controller.EnterGroupDirectory(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "加入群聊成功", resp.Message)
}

func TestGroupInfoController_LeaveGroup_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"LeaveGroup",
		mock.MatchedBy(func(req *request.LeaveGroupRequest) bool {
			return req != nil && req.UserId == "u-1" && req.GroupId == "g-1"
		}),
	).Return("退出群聊成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/leaveGroup", `{"user_id":"u-1","group_id":"g-1"}`)
	controller.LeaveGroup(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "退出群聊成功", resp.Message)
}

func TestGroupInfoController_DismissGroup_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"DismissGroup",
		mock.MatchedBy(func(req *request.DismissGroupRequest) bool {
			return req != nil && req.OwnerId == "u-1" && req.GroupId == "g-1"
		}),
	).Return("解散群聊成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/dismissGroup", `{"owner_id":"u-1","group_id":"g-1"}`)
	controller.DismissGroup(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "解散群聊成功", resp.Message)
}

func TestGroupInfoController_GetGroupInfo_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	expected := &respond.GetGroupInfoRespond{
		Uuid:      "g-1",
		Name:      "后端组",
		Notice:    "欢迎加入",
		MemberCnt: 10,
		OwnerId:   "u-1",
		AddMode:   1,
		Status:    1,
		Avatar:    "group.png",
	}
	service.On(
		"GetGroupInfo",
		mock.MatchedBy(func(req *request.GetGroupInfoRequest) bool {
			return req != nil && req.GroupId == "g-1"
		}),
	).Return("获取群信息成功", expected, constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/getGroupInfo", `{"group_id":"g-1"}`)
	controller.GetGroupInfo(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetGroupInfoResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "获取群信息成功", resp.Message)
	assert.Equal(t, expected, resp.Data)
}

func TestGroupInfoController_UpdateGroupInfo_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"UpdateGroupInfo",
		mock.MatchedBy(func(req *request.UpdateGroupInfoRequest) bool {
			return req != nil &&
				req.OwnerId == "u-1" &&
				req.Uuid == "g-1" &&
				req.Name == "新群名" &&
				req.Avatar == "new.png" &&
				req.AddMode == 2 &&
				req.Notice == "new notice"
		}),
	).Return("修改群信息成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext(
		"/api/v1/group/updateGroupInfo",
		`{"owner_id":"u-1","uuid":"g-1","name":"新群名","avatar":"new.png","add_mode":2,"notice":"new notice"}`,
	)
	controller.UpdateGroupInfo(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "修改群信息成功", resp.Message)
}

func TestGroupInfoController_GetGroupInfoList_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	expected := []respond.GetGroupListRespond{
		{Uuid: "g-1", Name: "后端组", OwnerId: "u-1", Status: 0, IsDeleted: false},
		{Uuid: "g-2", Name: "前端组", OwnerId: "u-2", Status: 1, IsDeleted: true},
	}
	service.On("GetGroupInfoList").Return("获取成功", expected, constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/getGroupInfoList", "")
	controller.GetGroupInfoList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetGroupInfoListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "获取成功", resp.Message)
	assert.Equal(t, expected, resp.Data)
}

func TestGroupInfoController_DeleteGroups_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"DeleteGroups",
		mock.MatchedBy(func(req *request.DeleteGroupsRequest) bool {
			return req != nil && assert.ObjectsAreEqual([]string{"g-1", "g-2"}, req.UuidList)
		}),
	).Return("删除群聊成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/deleteGroups", `{"uuid_list":["g-1","g-2"]}`)
	controller.DeleteGroups(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "删除群聊成功", resp.Message)
}

func TestGroupInfoController_SetGroupsStatus_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"SetGroupsStatus",
		mock.MatchedBy(func(req *request.SetGroupsStatusRequest) bool {
			return req != nil &&
				req.Status == 1 &&
				assert.ObjectsAreEqual([]string{"g-1", "g-2"}, req.UuidList)
		}),
	).Return("设置群状态成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/setGroupsStatus", `{"uuid_list":["g-1","g-2"],"status":1}`)
	controller.SetGroupsStatus(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "设置群状态成功", resp.Message)
}

func TestGroupInfoController_GetGroupMemberList_BindJSONError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	groupInfoService := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(groupInfoService)

	ctx, recorder := newGroupInfoContext("/api/v1/group/getGroupMemberList", "{")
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

	ctx, recorder := newGroupInfoContext(`/api/v1/group/getGroupMemberList`, `{"group_id":"g-1"}`)
	controller.GetGroupMemberList(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetGroupMemberListResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "获取成功", resp.Message)
	assert.Equal(t, expected, resp.Data)
}

func TestGroupInfoController_RemoveGroupMembers_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"RemoveGroupMembers",
		mock.MatchedBy(func(req *request.RemoveGroupMembersRequest) bool {
			return req != nil &&
				req.GroupId == "g-1" &&
				req.OwnerId == "u-1" &&
				assert.ObjectsAreEqual([]string{"u-2", "u-3"}, req.UuidList)
		}),
	).Return("移除群成员成功", constants.JsonBackRetSuccess).Once()

	ctx, recorder := newGroupInfoContext(
		"/api/v1/group/removeGroupMembers",
		`{"group_id":"g-1","owner_id":"u-1","uuid_list":["u-2","u-3"]}`,
	)
	controller.RemoveGroupMembers(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "移除群成员成功", resp.Message)
}

func TestGroupInfoController_CreateGroup_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"CreateGroup",
		mock.MatchedBy(func(req *request.CreateGroupRequest) bool {
			return req != nil && req.OwnerId == "u-1" && req.Name == ""
		}),
	).Return("参数错误", constants.JsonBackRetBadRequest).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/createGroup", `{"owner_id":"u-1","name":""}`)
	controller.CreateGroup(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeBaseResp(t, recorder.Body.Bytes())
	assert.Equal(t, 400, resp.Code)
	assert.Equal(t, "参数错误", resp.Message)
}

func TestGroupInfoController_GetGroupInfo_Failure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := mocks.NewGroupInfoServiceInterface(t)
	controller := v1.NewGroupInfoController(service)

	service.On(
		"GetGroupInfo",
		mock.MatchedBy(func(req *request.GetGroupInfoRequest) bool {
			return req != nil && req.GroupId == "g-error"
		}),
	).Return(constants.SYSTEM_ERROR, nil, constants.JsonBackRetFailure).Once()

	ctx, recorder := newGroupInfoContext("/api/v1/group/getGroupInfo", `{"group_id":"g-error"}`)
	controller.GetGroupInfo(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	resp := decodeGetGroupInfoResp(t, recorder.Body.Bytes())
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, constants.SYSTEM_ERROR, resp.Message)
	assert.Nil(t, resp.Data)
}
