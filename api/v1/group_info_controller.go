package v1

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GroupInfoControllerInterface interface {
	CreateGroup(c *gin.Context)
	LoadMyGroup(c *gin.Context)
	CheckGroupAddMode(c *gin.Context)
	EnterGroupDirectory(c *gin.Context)
	LeaveGroup(c *gin.Context)
	DismissGroup(c *gin.Context)
	GetGroupInfo(c *gin.Context)
	UpdateGroupInfo(c *gin.Context)
	GetGroupInfoList(c *gin.Context)
	DeleteGroups(c *gin.Context)
	SetGroupsStatus(c *gin.Context)
	GetGroupMemberList(c *gin.Context)
	RemoveGroupMembers(c *gin.Context)
}

type GroupInfoController struct {
	groupInfoService gorm.GroupInfoServiceInterface
}

func NewGroupInfoController(groupInfoService gorm.GroupInfoServiceInterface) *GroupInfoController {
	return &GroupInfoController{
		groupInfoService: groupInfoService,
	}
}
func (g *GroupInfoController) CreateGroup(c *gin.Context) {
	req := &request.CreateGroupRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, code := g.groupInfoService.CreateGroup(req)
	JsonBack(c, msg, code, nil)

}

func (g *GroupInfoController) LoadMyGroup(c *gin.Context) {
	req := &request.OwnlistRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		return
	}
	msg, groupList, code := g.groupInfoService.LoadMyGroup(req.OwnerId)
	JsonBack(c, msg, code, groupList)
}

func (g *GroupInfoController) CheckGroupAddMode(c *gin.Context) {
	req := &request.CheckGroupAddModeRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		return
	}
	msg, addMode, code := g.groupInfoService.CheckGroupAddMode(req)
	JsonBack(c, msg, code, addMode)
}

func (g *GroupInfoController) EnterGroupDirectory(c *gin.Context) {
	req := &request.EnterGroupDirectlyRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, code := g.groupInfoService.EnterGroupDirectly(req)
	JsonBack(c, msg, code, nil)
}

func (g *GroupInfoController) LeaveGroup(c *gin.Context) {
	req := &request.LeaveGroupRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, code := g.groupInfoService.LeaveGroup(req)
	JsonBack(c, msg, code, nil)
}

func (g *GroupInfoController) DismissGroup(c *gin.Context) {
	req := &request.DismissGroupRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, code := g.groupInfoService.DismissGroup(req)
	JsonBack(c, msg, code, nil)
}

func (g *GroupInfoController) GetGroupInfo(c *gin.Context) {
	req := &request.GetGroupInfoRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, groupInfo, code := g.groupInfoService.GetGroupInfo(req)
	JsonBack(c, msg, code, groupInfo)
}

func (g *GroupInfoController) UpdateGroupInfo(c *gin.Context) {
	req := &request.UpdateGroupInfoRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, code := g.groupInfoService.UpdateGroupInfo(req)
	JsonBack(c, msg, code, nil)

}

func (g *GroupInfoController) GetGroupInfoList(c *gin.Context) {
	msg, groupList, code := g.groupInfoService.GetGroupInfoList()
	JsonBack(c, msg, code, groupList)
}

func (g *GroupInfoController) DeleteGroups(c *gin.Context) {
	req := &request.DeleteGroupsRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, code := g.groupInfoService.DeleteGroups(req)
	JsonBack(c, msg, code, nil)
}

func (g *GroupInfoController) SetGroupsStatus(c *gin.Context) {
	req := &request.SetGroupsStatusRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, code := g.groupInfoService.SetGroupsStatus(req)
	JsonBack(c, msg, code, nil)
}

func (g *GroupInfoController) GetGroupMemberList(c *gin.Context) {
	req := &request.GetGroupMemberListRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	info, responds, code := g.groupInfoService.GetGroupMemberList(req)
	JsonBack(c, info, code, responds)
}

func (g *GroupInfoController) RemoveGroupMembers(c *gin.Context) {
	req := &request.RemoveGroupMembersRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	msg, code := g.groupInfoService.RemoveGroupMembers(req)
	JsonBack(c, msg, code, nil)
}
