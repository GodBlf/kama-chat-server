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
}

func NewApp(msg v1.MessageControllerInterface, userInfoContoller v1.UserInfoControllerInterface, groupInfoController v1.GroupInfoControllerInterface) *App {
	return &App{
		router:              gin.Default(),
		userInfoContoller:   userInfoContoller,
		groupInfoController: groupInfoController,
		messageController:   msg,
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
	a.router.POST("/user/sendSmsCode", a.userInfoContoller.SendSmsCode)

	a.router.POST("/group/createGroup", a.groupInfoController.CreateGroup)
	a.router.POST("/group/loadMyGroup", a.groupInfoController.LoadMyGroup)
	a.router.POST("/group/checkGroupAddMode", a.groupInfoController.CheckGroupAddMode)
	a.router.POST("/group/enterGroupDirectly", a.groupInfoController.EnterGroupDirectory)
	a.router.POST("/group/leaveGroup", a.groupInfoController.LeaveGroup)
	a.router.POST("/group/dismissGroup", a.groupInfoController.DismissGroup)
	a.router.POST("/group/getGroupInfo", a.groupInfoController.GetGroupInfo)
	a.router.POST("/group/updateGroupInfo", a.groupInfoController.UpdateGroupInfo)
	a.router.POST("/group/getGroupMemberList", a.groupInfoController.GetGroupMemberList)
	a.router.POST("/group/removeGroupMembers", a.groupInfoController.RemoveGroupMembers)
}
