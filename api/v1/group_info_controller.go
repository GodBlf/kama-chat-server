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
}

type GroupInfoController struct {
	groupInfoService gorm.GroupInfoServiceInterface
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
