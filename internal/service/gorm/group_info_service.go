package gorm

import (
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
)

type GroupInfoServiceInterface interface {
	CreateGroup(req *request.CreateGroupRequest) (string, int)
	LoadMyGroup(ownerId string) (string, []respond.LoadMyGroupRespond, int)
}
type GroupInfoService struct {
	groupInfoDao dao.GroupInfoDaoInterface
}

func (g *GroupInfoService) CreateGroup(req *request.CreateGroupRequest) (string, int) {
	return g.groupInfoDao.CreateGroup(req)
}

func (g *GroupInfoService) LoadMyGroup(ownerId string) (string, []respond.LoadMyGroupRespond, int) {
	return g.groupInfoDao.LoadMyGroup(ownerId)

}
