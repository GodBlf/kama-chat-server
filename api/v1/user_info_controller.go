package v1

import (
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

//go:generate mockgen -source=user_info_controller.go -destination=../mock/user_info_controller_mock.go -package=mock
type UserInfoControllerInterface interface {
	Login(c *gin.Context)
	Register(c *gin.Context)
	SendSmsCode(c *gin.Context)
	UpdateUserInfo(c *gin.Context)
	GetUserInfo(c *gin.Context)
	GetUserInfoList(c *gin.Context)
	AbleUsers(c *gin.Context)
	DisableUsers(c *gin.Context)
	DeleteUsers(c *gin.Context)
	SetAdmin(c *gin.Context)
}
type UserInfoController struct {
	userInfoService gorm.UserInfoServiceInterface
}

func NewUserInfoController(u gorm.UserInfoServiceInterface) *UserInfoController {
	return &UserInfoController{userInfoService: u}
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
	massage, userInfo, ret := u.userInfoService.Login(loginRequest)
	JsonBack(c, massage, ret, userInfo)
}

func (u *UserInfoController) SendSmsCode(c *gin.Context) {
	send := &request.SendSmsCodeRequest{}
	err := c.BindJSON(send)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		},
		)
		return
	}
	info, code := u.userInfoService.SendSmsCode(send.Telephone)
	JsonBack(c, info, code, nil)

}

func (u *UserInfoController) Register(c *gin.Context) {
	req := &request.RegisterRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	zlog.Debug("注册请求参数", zap.Any("request", req))
	register, respond, i := u.userInfoService.Register(req, c)
	JsonBack(c, register, i, respond)
}

func (u *UserInfoController) UpdateUserInfo(c *gin.Context) {
	req := &request.UpdateUserInfoRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	info, code := u.userInfoService.UpdateUserInfo(req)
	JsonBack(c, info, code, nil)
}

func (u *UserInfoController) GetUserInfo(c *gin.Context) {
	req := &request.GetUserInfoRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	info, respond, code := u.userInfoService.GetUserInfo(req.Uuid)
	JsonBack(c, info, code, respond)

}

func (u *UserInfoController) GetUserInfoList(c *gin.Context) {
	userlist := &request.GetUserInfoListRequest{}
	err := c.BindJSON(userlist)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	infoList, responds, code := u.userInfoService.GetUserInfoList(userlist)
	JsonBack(c, infoList, code, responds)
}

func (u *UserInfoController) AbleUsers(c *gin.Context) {
	req := &request.AbleUsersRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	info, code := u.userInfoService.AbleUsers(req)
	JsonBack(c, info, code, nil)
}

func (u *UserInfoController) DisableUsers(c *gin.Context) {
	req := &request.AbleUsersRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	info, code := u.userInfoService.DisableUsers(req)
	JsonBack(c, info, code, nil)
}

func (u *UserInfoController) DeleteUsers(c *gin.Context) {
	req := &request.AbleUsersRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	info, code := u.userInfoService.DeleteUsers(req)
	JsonBack(c, info, code, nil)
}

func (u *UserInfoController) SetAdmin(c *gin.Context) {
	req := &request.AbleUsersRequest{}
	err := c.BindJSON(req)
	if err != nil {
		zlog.Error(err.Error())
		c.JSON(http.StatusOK, gin.H{
			"code":    500,
			"message": constants.SYSTEM_ERROR,
		})
		return
	}
	info, code := u.userInfoService.SetAdmin(req)
	JsonBack(c, info, code, nil)
}
