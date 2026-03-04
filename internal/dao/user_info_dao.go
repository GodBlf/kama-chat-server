package dao

import (
	"errors"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserInfoDaoInterface interface {
	GetUserInfoByTelephone(req *request.LoginRequest) (string, *model.UserInfo, int)
	GetRedisKey(ctx *gin.Context, key string) (string, error)
	CheckTelephoneExist(telephone string) (string, int)
	UpdateUserInfo(req *request.UpdateUserInfoRequest) (string, int)
}

type UserInfoDao struct {
	redisDB *redis.Client
	gormDB  *gorm.DB
}

func NewUserInfoDao(g *gorm.DB, r *redis.Client) *UserInfoDao {
	return &UserInfoDao{gormDB: g,
		redisDB: r,
	}
}
func (u *UserInfoDao) GetRedisKey(ctx *gin.Context, key string) (string, error) {
	result, err := u.redisDB.Get(ctx, key).Result()
	if err != nil {
		ok := errors.Is(err, redis.Nil)
		if ok {
			zlog.Info("该key不存在")
			return "", err
		}
		zlog.Error("获取redis key失败, err: %s", zap.Error(err))
		return "", err
	}
	return result, nil
}
func (u *UserInfoDao) GetUserInfoByTelephone(req *request.LoginRequest) (string, *model.UserInfo, int) {
	user := &model.UserInfo{}
	err := u.gormDB.First(user, "telephone = ?", req.Telephone).Error
	if err != nil {
		ok := errors.Is(err, gorm.ErrRecordNotFound)
		if ok {
			zlog.Error("用户不存在,请注册")
			return "用户不存在,请注册", nil, constants.JsonBackRetBadRequest
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, constants.JsonBackRetFailure
	}
	return "", user, constants.JsonBackRetSuccess
}

func (u *UserInfoDao) CheckTelephoneExist(telephone string) (string, int) {
	user := &model.UserInfo{}
	err := u.gormDB.Where("telephone = ?", telephone).First(user).Error
	if err != nil {
		ok := errors.Is(err, gorm.ErrRecordNotFound)
		if ok {
			zlog.Info("该电话不存在,可以注册")
			return "", 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	zlog.Info("该电话已存在,注册失败")
	return "该电话已存在,注册失败", -2
}

func (u *UserInfoDao) UpdateUserInfo(req *request.UpdateUserInfoRequest) (string, int) {
	user := &model.UserInfo{}
	err := u.gormDB.First(user, "uuid = ?", req.Uuid).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Signature != "" {
		user.Signature = req.Signature
	}
	if req.Birthday != "" {
		user.Birthday = req.Birthday
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	err = u.gormDB.Save(user).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "修改用户信息成功", 0
}
