package v1

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/pkg/constants"

	"github.com/gin-gonic/gin"
)

type ContactControllerInterface interface {
	GetUserList(ctx *gin.Context)
	LoadMyJoinedGroup(ctx *gin.Context)
	DeleteContact(ctx *gin.Context)
	ApplyContact(ctx *gin.Context)
	GetNewContactList(ctx *gin.Context)
	PassContactApply(ctx *gin.Context)
	BlackContact(ctx *gin.Context)
	CancelBlackContact(ctx *gin.Context)
	GetAddGroupList(ctx *gin.Context)
	RefuseContactApply(ctx *gin.Context)
	BlackApply(ctx *gin.Context)
}
type ContactController struct {
	contactService gorm.ContactServiceInterface
}

func NewContactController(contactService gorm.ContactServiceInterface) *ContactController {
	return &ContactController{
		contactService: contactService,
	}
}

func (c *ContactController) GetUserList(ctx *gin.Context) {
	req := &request.OwnlistRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, rsp, ret := c.contactService.GetUserList(req)
	JsonBack(ctx, message, ret, rsp)
}
func (c *ContactController) LoadMyJoinedGroup(ctx *gin.Context) {
	req := &request.OwnlistRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, rsp, ret := c.contactService.LoadMyJoinedGroup(req)
	JsonBack(ctx, message, ret, rsp)
}

func (c *ContactController) DeleteContact(ctx *gin.Context) {
	req := &request.DeleteContactRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := c.contactService.DeleteContact(req.OwnerId, req.ContactId)
	JsonBack(ctx, message, ret, nil)
}

func (c *ContactController) ApplyContact(ctx *gin.Context) {
	req := &request.ApplyContactRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := c.contactService.ApplyContact(req)
	JsonBack(ctx, message, ret, nil)

}
func (c *ContactController) GetNewContactList(ctx *gin.Context) {
	req := &request.OwnlistRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, rsp, ret := c.contactService.GetNewContactList(req.OwnerId)
	JsonBack(ctx, message, ret, rsp)
}

func (c *ContactController) PassContactApply(ctx *gin.Context) {
	req := &request.PassContactApplyRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := c.contactService.PassContactApply(req.OwnerId, req.ContactId)
	JsonBack(ctx, message, ret, nil)
}

func (c *ContactController) BlackContact(ctx *gin.Context) {
	req := &request.BlackContactRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := c.contactService.BlackContact(req.OwnerId, req.ContactId)
	JsonBack(ctx, message, ret, nil)
}

func (c *ContactController) CancelBlackContact(ctx *gin.Context) {
	req := &request.BlackContactRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := c.contactService.CancelBlackContact(req.OwnerId, req.ContactId)
	JsonBack(ctx, message, ret, nil)
}

func (c *ContactController) GetAddGroupList(ctx *gin.Context) {
	req := &request.AddGroupListRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, rsp, ret := c.contactService.GetAddGroupList(req.GroupId)
	JsonBack(ctx, message, ret, rsp)
}

func (c *ContactController) RefuseContactApply(ctx *gin.Context) {
	req := &request.PassContactApplyRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := c.contactService.RefuseContactApply(req.OwnerId, req.ContactId)
	JsonBack(ctx, message, ret, nil)
}

func (c *ContactController) BlackApply(ctx *gin.Context) {
	req := &request.BlackApplyRequest{}
	if err := ctx.BindJSON(req); err != nil {
		ctx.JSON(200, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	message, ret := c.contactService.BlackApply(req.OwnerId, req.ContactId)
	JsonBack(ctx, message, ret, nil)
}
