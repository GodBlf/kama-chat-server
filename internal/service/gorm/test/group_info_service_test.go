package test

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/mocks"
	"kama-chat-server/pkg/constants"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGroupInfoService_CreateGroup_Success(t *testing.T) {
	gidDao := mocks.NewGroupInfoDaoInterface(t)
	service := gorm.NewGroupInfoService(gidDao)
	req := &request.CreateGroupRequest{
		OwnerId: "u-1",
		Name:    "学习群",
		Notice:  "一起学 Go",
		AddMode: 1,
		Avatar:  "group.png",
	}

	gidDao.On(
		"CreateGroup",
		mock.MatchedBy(func(input *request.CreateGroupRequest) bool {
			return input != nil &&
				input.OwnerId == req.OwnerId &&
				input.Name == req.Name &&
				input.Notice == req.Notice &&
				input.AddMode == req.AddMode &&
				input.Avatar == req.Avatar
		}),
	).Return("创建成功", constants.JsonBackRetSuccess).Once()

	msg, ret := service.CreateGroup(req)

	assert.Equal(t, "创建成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestGroupInfoService_LoadMyGroup_Success(t *testing.T) {
	gidDao := mocks.NewGroupInfoDaoInterface(t)
	service := gorm.NewGroupInfoService(gidDao)
	ownerID := "u-1"
	expected := []respond.LoadMyGroupRespond{
		{
			GroupId:   "g-1",
			GroupName: "后端一群",
			Avatar:    "g1.png",
		},
		{
			GroupId:   "g-2",
			GroupName: "后端二群",
			Avatar:    "g2.png",
		},
	}

	gidDao.On("LoadMyGroup", ownerID).Return("获取成功", expected, constants.JsonBackRetSuccess).Once()

	msg, groups, ret := service.LoadMyGroup(ownerID)

	assert.Equal(t, "获取成功", msg)
	assert.Equal(t, expected, groups)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestGroupInfoService_CheckGroupAddMode_UsesGroupIDFromRequest(t *testing.T) {
	gidDao := mocks.NewGroupInfoDaoInterface(t)
	service := gorm.NewGroupInfoService(gidDao)
	req := &request.CheckGroupAddModeRequest{
		GroupId: "g-1",
	}

	gidDao.On("CheckGroupAddMode", req.GroupId).Return("获取成功", int8(2), constants.JsonBackRetSuccess).Once()

	msg, addMode, ret := service.CheckGroupAddMode(req)

	assert.Equal(t, "获取成功", msg)
	assert.Equal(t, int8(2), addMode)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestGroupInfoService_GetGroupMemberList_UsesRequest(t *testing.T) {
	gidDao := mocks.NewGroupInfoDaoInterface(t)
	service := gorm.NewGroupInfoService(gidDao)
	req := &request.GetGroupMemberListRequest{
		GroupId: "g-1",
	}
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

	gidDao.On(
		"GetGroupMemberList",
		mock.MatchedBy(func(input *request.GetGroupMemberListRequest) bool {
			return input != nil && input.GroupId == req.GroupId
		}),
	).Return("获取成功", expected, constants.JsonBackRetSuccess).Once()

	msg, members, ret := service.GetGroupMemberList(req)

	assert.Equal(t, "获取成功", msg)
	assert.Equal(t, expected, members)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestGroupInfoService_GetGroupInfoList_Success(t *testing.T) {
	gidDao := mocks.NewGroupInfoDaoInterface(t)
	service := gorm.NewGroupInfoService(gidDao)
	expected := []respond.GetGroupListRespond{
		{Uuid: "g-1", Name: "后端组", OwnerId: "u-1", Status: 0, IsDeleted: false},
		{Uuid: "g-2", Name: "前端组", OwnerId: "u-2", Status: 1, IsDeleted: true},
	}

	gidDao.On("GetGroupInfoList").Return("获取成功", expected, constants.JsonBackRetSuccess).Once()

	msg, groups, ret := service.GetGroupInfoList()
	assert.Equal(t, "获取成功", msg)
	assert.Equal(t, expected, groups)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestGroupInfoService_DeleteGroups_UsesUUIDListFromRequest(t *testing.T) {
	gidDao := mocks.NewGroupInfoDaoInterface(t)
	service := gorm.NewGroupInfoService(gidDao)
	req := &request.DeleteGroupsRequest{
		UuidList: []string{"g-1", "g-2"},
	}

	gidDao.On("DeleteGroups", req.UuidList).Return("删除成功", constants.JsonBackRetSuccess).Once()

	msg, ret := service.DeleteGroups(req)
	assert.Equal(t, "删除成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestGroupInfoService_SetGroupsStatus_UsesRequest(t *testing.T) {
	gidDao := mocks.NewGroupInfoDaoInterface(t)
	service := gorm.NewGroupInfoService(gidDao)
	req := &request.SetGroupsStatusRequest{
		UuidList: []string{"g-1", "g-2"},
		Status:   1,
	}

	gidDao.On("SetGroupsStatus", req.UuidList, req.Status).Return("设置成功", constants.JsonBackRetSuccess).Once()

	msg, ret := service.SetGroupsStatus(req)
	assert.Equal(t, "设置成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}

func TestGroupInfoService_RemoveGroupMembers_UsesRequest(t *testing.T) {
	gidDao := mocks.NewGroupInfoDaoInterface(t)
	service := gorm.NewGroupInfoService(gidDao)
	req := &request.RemoveGroupMembersRequest{
		GroupId:  "g-1",
		OwnerId:  "u-1",
		UuidList: []string{"u-2", "u-3"},
	}

	gidDao.On(
		"RemoveGroupMembers",
		mock.MatchedBy(func(input *request.RemoveGroupMembersRequest) bool {
			return input != nil &&
				input.GroupId == req.GroupId &&
				input.OwnerId == req.OwnerId &&
				assert.ObjectsAreEqual(req.UuidList, input.UuidList)
		}),
	).Return("移除成功", constants.JsonBackRetSuccess).Once()

	msg, ret := service.RemoveGroupMembers(req)
	assert.Equal(t, "移除成功", msg)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)
}
