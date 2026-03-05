package dao

import (
	"encoding/json"
	"fmt"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/enum/contact/contact_status_enum"
	"kama-chat-server/pkg/enum/contact/contact_type_enum"
	"kama-chat-server/pkg/enum/group_info/group_status_enum"
	"kama-chat-server/pkg/util/random"
	"kama-chat-server/pkg/zlog"
	"time"

	"gorm.io/gorm"
)

type GroupInfoDaoInterface interface {
	CreateGroup(req *request.CreateGroupRequest) (string, int)
	LoadMyGroup(ownerId string) (string, []respond.LoadMyGroupRespond, int)
}

type GroupInfoDao struct {
	gormDB *gorm.DB
}

func NewGroupInfoDao(gormDB *gorm.DB) GroupInfoDaoInterface {
	return &GroupInfoDao{gormDB: gormDB}
}

func (g *GroupInfoDao) CreateGroup(req *request.CreateGroupRequest) (string, int) {
	group := &model.GroupInfo{
		Uuid:      fmt.Sprintf("G%s", random.GetNowAndLenRandomString(11)),
		Name:      req.Name,
		Notice:    req.Notice,
		OwnerId:   req.OwnerId,
		MemberCnt: 1,
		AddMode:   req.AddMode,
		Avatar:    req.Avatar,
		Status:    group_status_enum.NORMAL,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	members := make([]string, 0)
	members = append(members, req.OwnerId)
	var err error
	group.Members, err = json.Marshal(members)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	err = g.gormDB.Create(group).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	contact := &model.UserContact{
		UserId:      req.OwnerId,
		ContactId:   group.Uuid,
		ContactType: contact_type_enum.GROUP,
		Status:      contact_status_enum.NORMAL,
		CreatedAt:   time.Now(),
		UpdateAt:    time.Now(),
	}

	err = g.gormDB.Create(contact).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "创建成功", 0
}

func (g *GroupInfoDao) LoadMyGroup(ownerId string) (string, []respond.LoadMyGroupRespond, int) {
	glist := make([]model.GroupInfo, 0)
	err := g.gormDB.Order("created_at DESC").Where("owner_id = ?", ownerId).Find(&glist).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	rlist := make([]respond.LoadMyGroupRespond, 0)
	for _, groupInfo := range glist {
		rlist = append(rlist,
			respond.LoadMyGroupRespond{
				GroupId:   groupInfo.Uuid,
				GroupName: groupInfo.Name,
				Avatar:    groupInfo.Avatar,
			},
		)

	}
	return "获取成功", rlist, 0

}
