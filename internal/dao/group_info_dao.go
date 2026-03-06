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
	"slices"
	"time"

	"gorm.io/gorm"
)

type GroupInfoDaoInterface interface {
	CreateGroup(req *request.CreateGroupRequest) (string, int)
	LoadMyGroup(ownerId string) (string, []respond.LoadMyGroupRespond, int)
	CheckGroupAddMode(groupId string) (string, int8, int)
	EnterGroupDirectly(req *request.EnterGroupDirectlyRequest) (string, int)
	LeaveGroup(req *request.LeaveGroupRequest) (string, int)
	DismissGroup(req *request.DismissGroupRequest) (string, int)
	GetGroupInfo(gid string) (string, *respond.GetGroupInfoRespond, int)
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

func (g *GroupInfoDao) CheckGroupAddMode(groupId string) (string, int8, int) {
	group := &model.GroupInfo{}
	err := g.gormDB.Where("uuid = ?", groupId).First(group).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, 0, -1
	}
	return "获取成功", group.AddMode, 0
}

func (g *GroupInfoDao) EnterGroupDirectly(req *request.EnterGroupDirectlyRequest) (string, int) {
	group := &model.GroupInfo{}
	err := g.gormDB.Where("uuid = ?", req.OwnerId).First(group).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	mbs := make([]string, 0)
	err = json.Unmarshal(group.Members, &mbs)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	mbs = append(mbs, req.ContactId)
	marshal, err := json.Marshal(mbs)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	group.Members = marshal
	group.MemberCnt++
	err = g.gormDB.Save(group).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	usercontact := &model.UserContact{
		UserId:      req.ContactId,
		ContactId:   req.OwnerId,
		ContactType: contact_type_enum.GROUP,
		Status:      contact_status_enum.NORMAL,
		CreatedAt:   time.Now(),
		UpdateAt:    time.Now(),
	}
	err = g.gormDB.Create(usercontact).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "加入成功", 0
}

func (g *GroupInfoDao) LeaveGroup(req *request.LeaveGroupRequest) (string, int) {
	gro := &model.GroupInfo{}
	err := g.gormDB.Where("uuid =?", req.GroupId).First(gro).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	mbs := make([]string, 0)
	err = json.Unmarshal(gro.Members, &mbs)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	// 直接返回布尔表达式即可，不需要 if-else
	mbs = slices.DeleteFunc(mbs, func(e string) bool {
		return e == req.UserId
	})
	marshal, err := json.Marshal(mbs)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	gro.Members = marshal
	gro.MemberCnt--
	err = g.gormDB.Save(gro).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	//软删除会话
	dele := &gorm.DeletedAt{
		Time:  time.Now(),
		Valid: true,
	}
	err = g.gormDB.Model(&model.Session{}).Where("send_id = ? AND receive_id= ?",
		req.UserId, req.GroupId,
	).Update("deleted_at", dele).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	//软删除联系人
	err = g.gormDB.Model(&model.UserContact{}).Where(
		"user_id = ? AND contact_id = ?", req.UserId, req.GroupId,
	).Updates(map[string]any{
		"deleted_at": dele,
		"status":     contact_status_enum.QUIT_GROUP,
	}).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	//删除申请记录
	err = g.gormDB.Model(&model.ContactApply{}).Where("contact_id = ? AND user_id = ?",
		req.GroupId, req.UserId,
	).Update("deleted_at", dele).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "退出成功", 0
}

func (g *GroupInfoDao) DismissGroup(req *request.DismissGroupRequest) (string, int) {
	panic("解散群聊功能未实现")
}

func (g *GroupInfoDao) GetGroupInfo(gid string) (string, *respond.GetGroupInfoRespond, int) {
	group := &model.GroupInfo{}
	err := g.gormDB.Where("uuid = ?", gid).First(group).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	res := &respond.GetGroupInfoRespond{
		Uuid:      group.Uuid,
		Name:      group.Name,
		Notice:    group.Notice,
		Avatar:    group.Avatar,
		MemberCnt: group.MemberCnt,
		AddMode:   group.AddMode,
		Status:    group.Status,
		OwnerId:   group.OwnerId,
	}
	if group.DeletedAt.Valid {
		res.IsDeleted = true
	} else {
		res.IsDeleted = false
	}
	return "获取成功", res, 0
}
