package v1

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/pkg/constants"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type UserInfoControllerInterface interface {
	Login(c *gin.Context)
}
type UserInfoController struct {
	userInfoService gorm.UserInfoServiceInterface
}

func NewUserInfoController() *UserInfoController {

}

func (u *UserInfoController) Login(c *gin.Context) {
	loginRequest := &request.LoginRequest{}
	err := c.BindJSON(loginRequest)
	if err != nil {
		zap.L().Error(err.Error())
		c.JSON(http.StatusOK,
			gin.H{
				"code":    500,
				"message": constants.SYSTEM_ERROR,
			},
		)
		return
	}
	//todo:service

}
