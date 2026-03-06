package gorm

import (
	"fmt"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi20170525 "github.com/alibabacloud-go/dysmsapi-20170525/v4/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"kama-chat-server/internal/config"
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/util/random"
	"kama-chat-server/pkg/zlog"
	"time"
)

//go:generate mockgen -source=user_info_service.go -destination=../mock/user_info_service_mock.go -package=mock
type UserInfoServiceInterface interface {
	Login(loginReq *request.LoginRequest) (string, *respond.LoginRespond, int)
	Register(req *request.RegisterRequest, ctx *gin.Context) (string, *respond.RegisterRespond, int)
	SendSmsCode(telephone string) (string, int)
	UpdateUserInfo(req *request.UpdateUserInfoRequest) (string, int)
	GetUserInfo(uuid string) (string, *respond.GetUserInfoRespond, int)
}

type UserInfoService struct {
	userInfoDao dao.UserInfoDaoInterface
}

func NewUserInfoService(u dao.UserInfoDaoInterface) *UserInfoService {
	return &UserInfoService{
		userInfoDao: u,
	}
}

func (u *UserInfoService) Register(req *request.RegisterRequest, ctx *gin.Context) (string, *respond.RegisterRespond, int) {
	key := "auth_code_" + req.Telephone
	code, err := u.userInfoDao.GetRedisKey(ctx, key)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	zlog.Info(code)
	//todo:sms
	panic(code)
}

func (u *UserInfoService) Login(loginReq *request.LoginRequest) (string, *respond.LoginRespond, int) {

	msg, user, ret := u.userInfoDao.GetUserInfoByTelephone(loginReq)
	if ret != 0 {
		return msg, nil, ret
	}
	if user.Password != loginReq.Password {
		zlog.Error(msg)
		return "密码错误", nil, constants.JsonBackRetBadRequest
	}
	res := &respond.LoginRespond{
		Uuid:      user.Uuid,
		Nickname:  user.Nickname,
		Telephone: user.Telephone,
		Avatar:    user.Avatar,
		Email:     user.Email,
		Gender:    user.Gender,
		Birthday:  user.Birthday,
		Signature: user.Signature,
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}
	year, month, day := user.CreatedAt.Date()
	res.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)
	return "登录成功", res, constants.JsonBackRetSuccess

}

var smsClient *dysmsapi20170525.Client

// createClient 使用AK&SK初始化账号Client
func createClient() (result *dysmsapi20170525.Client, err error) {
	// 工程代码泄露可能会导致 AccessKey 泄露，并威胁账号下所有资源的安全性。以下代码示例仅供参考。
	// 建议使用更安全的 STS 方式，更多鉴权访问方式请参见：https://help.aliyun.com/document_detail/378661.html。
	accessKeyID := config.GetConfig().AccessKeyID
	accessKeySecret := config.GetConfig().AccessKeySecret
	if smsClient == nil {
		config := &openapi.Config{
			// 必填，请确保代码运行环境设置了环境变量 ALIBABA_CLOUD_ACCESS_KEY_ID。
			AccessKeyId: tea.String(accessKeyID),
			// 必填，请确保代码运行环境设置了环境变量 ALIBABA_CLOUD_ACCESS_KEY_SECRET。
			AccessKeySecret: tea.String(accessKeySecret),
		}
		// Endpoint 请参考 https://api.aliyun.com/product/Dysmsapi
		config.Endpoint = tea.String("dysmsapi.aliyuncs.com")
		smsClient, err = dysmsapi20170525.NewClient(config)
	}
	return smsClient, err
}

func (u *UserInfoService) SendSmsCode(ctx *gin.Context, telephone string) (string, int) {
	return u.VerificationCode(ctx, telephone)
}

func (u *UserInfoService) VerificationCode(ctx *gin.Context, telephone string) (string, int) {
	client, err := createClient()
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	key := "auth_code_" + telephone
	redisV, err := u.userInfoDao.GetRedisKey(ctx, key)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	if redisV == "" {
		msg := "目前还不能发送验证码，请输入已发送的验证码"
		zlog.Info(msg)
		return msg, -2
	}
	// 验证码过期，重新生成
	code := fmt.Sprintf("%d", random.GetRandomInt(6))
	zlog.Debug("生成新验证码", zap.String("code", code))
	err = u.userInfoDao.SetKeyEx(ctx, key, code, time.Minute)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	sendSmsRequest := &dysmsapi20170525.SendSmsRequest{
		SignName:      tea.String("阿里云短信测试"),
		TemplateCode:  tea.String("SMS_154950909"), // 短信模板
		PhoneNumbers:  tea.String(telephone),
		TemplateParam: tea.String("{\"code\":\"" + code + "\"}"),
	}
	runtime := &util.RuntimeOptions{}
	// 目前使用的是测试专用签名，签名必须是“阿里云短信测试”，模板code为“SMS_154950909”
	rsp, err := client.SendSmsWithOptions(sendSmsRequest, runtime)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	zlog.Info(*util.ToJSONString(rsp))
	return "验证码发送成功，请及时在对应电话查收短信", 0
}

func (u *UserInfoService) UpdateUserInfo(req *request.UpdateUserInfoRequest) (string, int) {
	info, code := u.userInfoDao.UpdateUserInfo(req)
	return info, code
}
func (u *UserInfoService) GetUserInfo(uuid string) (string, *respond.GetUserInfoRespond, int) {
	return u.userInfoDao.GetUserInfoByUuid(uuid)
}
