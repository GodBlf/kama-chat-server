package https_server

import (
	"fmt"
	v1 "kama-chat-server/api/v1"
	"kama-chat-server/internal/config"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

type App struct {
	router              *gin.Engine
	userInfoContoller   v1.UserInfoControllerInterface
	groupInfoController v1.GroupInfoControllerInterface
	messageController   v1.MessageControllerInterface
	sessionController   v1.SessionControllerInterface
	contactController   v1.ContactControllerInterface
}

func NewApp(
	msg v1.MessageControllerInterface,
	userInfoContoller v1.UserInfoControllerInterface,
	groupInfoController v1.GroupInfoControllerInterface,
	sessionController v1.SessionControllerInterface,
	contactController v1.ContactControllerInterface,
) *App {
	return &App{
		router:              gin.Default(),
		userInfoContoller:   userInfoContoller,
		groupInfoController: groupInfoController,
		messageController:   msg,
		sessionController:   sessionController,
		contactController:   contactController,
	}
}

func (a *App) Run() {
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"*"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	a.router.Use(cors.New(corsConfig))
	a.router.Static("static/avatars", config.GetConfig().StaticAvatarPath)
	a.router.Static("/static/files", config.GetConfig().StaticFilePath)
	a.registerRoutes()
	a.router.Run(fmt.Sprintf(":%d", config.GetConfig().MainConfig.Port))
}

func (a *App) registerRoutes() {
	a.router.POST("/login", a.userInfoContoller.Login)
	a.router.POST("/register", a.userInfoContoller.Register)
	a.router.POST("/sendSmsCode", a.userInfoContoller.SendSmsCode)
	a.router.POST("/user/updateUserInfo", a.userInfoContoller.UpdateUserInfo)
	a.router.POST("/user/getUserInfo", a.userInfoContoller.GetUserInfo)
	a.router.POST("/user/getUserInfoList", a.userInfoContoller.GetUserInfoList)
	a.router.POST("/user/ableUsers", a.userInfoContoller.AbleUsers)
	a.router.POST("/user/disableUsers", a.userInfoContoller.DisableUsers)
	a.router.POST("/user/deleteUsers", a.userInfoContoller.DeleteUsers)
	a.router.POST("/user/setAdmin", a.userInfoContoller.SetAdmin)
	a.router.POST("/user/sendSmsCode", a.userInfoContoller.SendSmsCode)

	a.router.POST("/group/createGroup", a.groupInfoController.CreateGroup)
	a.router.POST("/group/loadMyGroup", a.groupInfoController.LoadMyGroup)
	a.router.POST("/group/checkGroupAddMode", a.groupInfoController.CheckGroupAddMode)
	a.router.POST("/group/enterGroupDirectly", a.groupInfoController.EnterGroupDirectory)
	a.router.POST("/group/leaveGroup", a.groupInfoController.LeaveGroup)
	a.router.POST("/group/dismissGroup", a.groupInfoController.DismissGroup)
	a.router.POST("/group/getGroupInfo", a.groupInfoController.GetGroupInfo)
	a.router.POST("/group/updateGroupInfo", a.groupInfoController.UpdateGroupInfo)
	a.router.POST("/group/getGroupInfoList", a.groupInfoController.GetGroupInfoList)
	a.router.POST("/group/deleteGroups", a.groupInfoController.DeleteGroups)
	a.router.POST("/group/setGroupsStatus", a.groupInfoController.SetGroupsStatus)
	a.router.POST("/group/getGroupMemberList", a.groupInfoController.GetGroupMemberList)
	a.router.POST("/group/removeGroupMembers", a.groupInfoController.RemoveGroupMembers)

	a.router.POST("/session/createSession", a.sessionController.CreateSession)
	a.router.POST("/session/openSession", a.sessionController.OpenSession)
	a.router.POST("/session/getUserSessionList", a.sessionController.GetUserSessionList)
	a.router.POST("/session/getGroupSessionList", a.sessionController.GetGroupSessionList)
	a.router.POST("/session/deleteSession", a.sessionController.DeleteSession)
	a.router.POST("/session/checkOpenSessionAllowed", a.sessionController.CheckOpenSessionAllowed)

	a.router.POST("/contact/getUserList", a.contactController.GetUserList)
	a.router.POST("/contact/loadMyJoinedGroup", a.contactController.LoadMyJoinedGroup)
	a.router.POST("/contact/deleteContact", a.contactController.DeleteContact)
	a.router.POST("/contact/applyContact", a.contactController.ApplyContact)
	a.router.POST("/contact/getNewContactList", a.contactController.GetNewContactList)
	a.router.POST("/contact/passContactApply", a.contactController.PassContactApply)
	a.router.POST("/contact/blackContact", a.contactController.BlackContact)
	a.router.POST("/contact/cancelBlackContact", a.contactController.CancelBlackContact)
	a.router.POST("/contact/getAddGroupList", a.contactController.GetAddGroupList)
	a.router.POST("/contact/refuseContactApply", a.contactController.RefuseContactApply)
	a.router.POST("/contact/blackApply", a.contactController.BlackApply)
}
