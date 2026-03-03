package https_server

import (
	"fmt"
	v1 "kama-chat-server/api/v1"
	"kama-chat-server/internal/config"

	"github.com/gin-gonic/gin"
)

type App struct {
	router            *gin.Engine
	userInfoContoller v1.UserInfoControllerInterface
}

func NewApp(userInfoContoller v1.UserInfoControllerInterface) *App {
	return &App{
		router:            gin.Default(),
		userInfoContoller: userInfoContoller,
	}
}

func (a *App) Run() {
	a.router.Static("static/avatars", config.GetConfig().StaticAvatarPath)
	a.router.Static("/static/files", config.GetConfig().StaticFilePath)
	a.router.POST("/login", a.userInfoContoller.Login)
	a.router.Run(fmt.Sprintf(":%d", config.GetConfig().MainConfig.Port))
}
