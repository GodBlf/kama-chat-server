package gorm

import (
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/pkg/constants"
)

type GroupInfoServiceInterface interface {
	CreateGroup(req *request.CreateGroupRequest) (string, int)
	LoadMyGroup(ownerId string) (string, []respond.LoadMyGroupRespond, int)
	CheckGroupAddMode(req *request.CheckGroupAddModeRequest) (string, int8, int)
	EnterGroupDirectly(req *request.EnterGroupDirectlyRequest) (string, int)
	LeaveGroup(req *request.LeaveGroupRequest) (string, int)
	DismissGroup(req *request.DismissGroupRequest) (string, int)
	GetGroupInfo(req *request.GetGroupInfoRequest) (string, *respond.GetGroupInfoRespond, int)
	UpdateGroupInfo(req *request.UpdateGroupInfoRequest) (string, int)
	GetGroupMemberList(req *request.GetGroupMemberListRequest) (string, []*respond.GetGroupMemberListRespond, int)
	RemoveGroupMembers(req *request.RemoveGroupMembersRequest) (string, int)
}
type GroupInfoService struct {
	groupInfoDao dao.GroupInfoDaoInterface
}

func NewGroupInfoService(groupInfoDao dao.GroupInfoDaoInterface) *GroupInfoService {
	return &GroupInfoService{
		groupInfoDao: groupInfoDao,
	}
}

func (g *GroupInfoService) CreateGroup(req *request.CreateGroupRequest) (string, int) {
	return g.groupInfoDao.CreateGroup(req)
}

func (g *GroupInfoService) LoadMyGroup(ownerId string) (string, []respond.LoadMyGroupRespond, int) {
	return g.groupInfoDao.LoadMyGroup(ownerId)

}

func (g *GroupInfoService) CheckGroupAddMode(req *request.CheckGroupAddModeRequest) (string, int8, int) {
	return g.groupInfoDao.CheckGroupAddMode(req.GroupId)
}

func (g *GroupInfoService) EnterGroupDirectly(req *request.EnterGroupDirectlyRequest) (string, int) {
	return g.groupInfoDao.EnterGroupDirectly(req)
}
func (g *GroupInfoService) LeaveGroup(req *request.LeaveGroupRequest) (string, int) {
	return g.groupInfoDao.LeaveGroup(req)
}

func (g *GroupInfoService) DismissGroup(req *request.DismissGroupRequest) (string, int) {
	return g.groupInfoDao.DismissGroup(req)
}

func (g *GroupInfoService) GetGroupInfo(req *request.GetGroupInfoRequest) (string, *respond.GetGroupInfoRespond, int) {
	return g.groupInfoDao.GetGroupInfo(req.GroupId)
}

func (g *GroupInfoService) UpdateGroupInfo(req *request.UpdateGroupInfoRequest) (string, int) {
	return g.groupInfoDao.UpdateGroupInfo(req)
}

func (g *GroupInfoService) GetGroupMemberList(req *request.GetGroupMemberListRequest) (string, []*respond.GetGroupMemberListRespond, int) {
	return g.groupInfoDao.GetGroupMemberList(req)
}

func (g *GroupInfoService) RemoveGroupMembers(req *request.RemoveGroupMembersRequest) (string, int) {
	type groupMemberRemover interface {
		RemoveGroupMembers(req *request.RemoveGroupMembersRequest) (string, int)
	}

	remover, ok := g.groupInfoDao.(groupMemberRemover)
	if !ok {
		return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
	}

	return remover.RemoveGroupMembers(req)
}
