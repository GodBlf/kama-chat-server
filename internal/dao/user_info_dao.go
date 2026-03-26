package dao

import (
	"database/sql"
	"errors"
	"fmt"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/enum/user_info/user_status_enum"
	"kama-chat-server/pkg/util/random"
	"kama-chat-server/pkg/zlog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=user_info_dao.go -destination=../mock/user_info_dao_mock.go -package=mock
type UserInfoDaoInterface interface {
	GetUserInfoByTelephone(req *request.LoginRequest) (string, *model.UserInfo, int)
	GetRedisKey(ctx *gin.Context, key string) (string, error)
	CheckTelephoneExist(telephone string) (string, int)
	UpdateUserInfo(req *request.UpdateUserInfoRequest) (string, int)
	GetUserInfoByUuid(uuid string) (string, *respond.GetUserInfoRespond, int)
	SetKeyEx(ctx *gin.Context, key string, value interface{}, expiration time.Duration) error
	CreateUser(req *request.RegisterRequest) (string, *respond.RegisterRespond, int)
	GetUserInfoList(req *request.GetUserInfoListRequest) (string, []*respond.GetUserListRespond, int)
	AbleUsers(uuidList []string) (string, int)
	DisableUsers(uuidList []string) (string, int)
	DeleteUsers(uuidList []string) (string, int)
	SetAdmin(uuidList []string, isAdmin int8) (string, int)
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

// redis
func (c *UserInfoDao) GetRedisKey(ctx *gin.Context, key string) (string, error) {
	result, err := c.redisDB.Get(ctx, key).Result()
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

func (c *UserInfoDao) SetKeyEx(ctx *gin.Context, key string, value interface{}, expiration time.Duration) error {
	err := c.redisDB.Set(ctx, key, value, expiration).Err()
	if err != nil {
		zlog.Error("设置redis key失败, err: %s", zap.Error(err))
		return err
	}
	return nil
}

func (c *UserInfoDao) name() {

}

func (c *UserInfoDao) GetUserInfoByTelephone(req *request.LoginRequest) (string, *model.UserInfo, int) {
	user := &model.UserInfo{}
	err := c.gormDB.First(user, "telephone = ?", req.Telephone).Error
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

func (c *UserInfoDao) CheckTelephoneExist(telephone string) (string, int) {
	user := &model.UserInfo{}
	err := c.gormDB.Where("telephone = ?", telephone).First(user).Error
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

func (c *UserInfoDao) UpdateUserInfo(req *request.UpdateUserInfoRequest) (string, int) {
	user := &model.UserInfo{}
	err := c.gormDB.First(user, "uuid = ?", req.Uuid).Error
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
	err = c.gormDB.Save(user).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "修改用户信息成功", 0
}

func (c *UserInfoDao) GetUserInfoByUuid(uuid string) (string, *respond.GetUserInfoRespond, int) {
	user := &model.UserInfo{}
	err := c.gormDB.Where("uuid = ?", uuid).First(user).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	res := &respond.GetUserInfoRespond{
		Uuid:      user.Uuid,
		Telephone: user.Telephone,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Birthday:  user.Birthday,
		Email:     user.Email,
		Gender:    user.Gender,
		Signature: user.Signature,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}
	return "获取用户信息成功", res, 0
}

func (c *UserInfoDao) CreateUser(req *request.RegisterRequest) (string, *respond.RegisterRespond, int) {
	user := &model.UserInfo{}
	user.Uuid = "U" + random.GetNowAndLenRandomString(11)
	user.Telephone = req.Telephone
	user.Password = req.Password
	user.Nickname = req.Nickname
	user.Avatar = "https://kama-chat-server.oss-cn-beijing.aliyuncs.com/default_avatar.png"
	user.CreatedAt = time.Now()
	user.IsAdmin = c.checkIsAdmin(user)
	user.Status = user_status_enum.NORMAL
	err := c.gormDB.Create(user).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	res := &respond.RegisterRespond{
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
	//fixme:lastonlineat应该在登录时更新，这里先设置为当前时间，后续优化
	user.LastOnlineAt = sql.NullTime{Time: time.Now(), Valid: true}
	year, month, day := user.CreatedAt.Date()
	res.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)
	return "注册成功", res, 0
}

func (c *UserInfoDao) checkIsAdmin(user *model.UserInfo) int8 {
	return user.IsAdmin
}

func (c *UserInfoDao) GetUserInfoList(req *request.GetUserInfoListRequest) (string, []*respond.GetUserListRespond, int) {
	users := make([]*model.UserInfo, 0)
	err := c.gormDB.Unscoped().Where("uuid !=?", req.OwnerId).Find(&users).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	ress := make([]*respond.GetUserListRespond, 0)
	for _, user := range users {
		res := &respond.GetUserListRespond{
			Uuid:      user.Uuid,
			Telephone: user.Telephone,
			Nickname:  user.Nickname,
			Status:    user.Status,
			IsAdmin:   user.IsAdmin,
		}
		if user.DeletedAt.Valid {
			res.IsDeleted = true
		} else {
			res.IsDeleted = false
		}
		ress = append(ress, res)

	}
	return "获取用户列表成功", ress, 0
}

func (c *UserInfoDao) AbleUsers(uuidList []string) (string, int) {
	users := make([]*model.UserInfo, 0)
	err := c.gormDB.Model(&model.UserInfo{}).Where("uuid in (?)", uuidList).Find(&users).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	for _, user := range users {
		user.Status = user_status_enum.NORMAL
		err := c.gormDB.Save(user).Error
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
	}
	//todo:redis删除用户相关的key

	// 删除所有"contact_user_list"开头的key
	//if err := myredis.DelKeysWithPrefix("contact_user_list"); err != nil {
	//	zlog.Error(err.Error())
	//}
	return "启用用户成功", 0

}

func (c *UserInfoDao) DisableUsers(uuidList []string) (string, int) {
	err := c.gormDB.Transaction(func(tx *gorm.DB) error {
		users := make([]*model.UserInfo, 0)
		if err := tx.Model(&model.UserInfo{}).Where("uuid IN ?", uuidList).Find(&users).Error; err != nil {
			return err
		}

		for _, user := range users {
			user.Status = user_status_enum.DISABLE
			if err := tx.Save(user).Error; err != nil {
				return err
			}
			sessions := make([]*model.Session, 0)
			if err := tx.Where("send_id = ? OR receive_id = ?", user.Uuid, user.Uuid).Find(&sessions).Error; err != nil {
				return err
			}
			for _, session := range sessions {
				session.DeletedAt = gorm.DeletedAt{
					Time:  time.Now(),
					Valid: true,
				}
				if err := tx.Save(session).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	//todo:redis删除用户相关的key

	// 删除所有"contact_user_list"开头的key
	//if err := myredis.DelKeysWithPrefix("contact_user_list"); err != nil {
	//	zlog.Error(err.Error())
	//}
	return "禁用用户成功", 0
}

func (c *UserInfoDao) DeleteUsers(uuidList []string) (string, int) {
	err := c.gormDB.Transaction(func(tx *gorm.DB) error {
		users := make([]*model.UserInfo, 0)
		if err := tx.Model(&model.UserInfo{}).Where("uuid IN ?", uuidList).Find(&users).Error; err != nil {
			return err
		}
		for _, user := range users {
			user.DeletedAt = gorm.DeletedAt{
				Time:  time.Now(),
				Valid: true,
			}
			if err := tx.Save(user).Error; err != nil {
				return err
			}

			sessions := make([]*model.Session, 0)
			if err := tx.Where("send_id = ? OR receive_id = ?", user.Uuid, user.Uuid).Find(&sessions).Error; err != nil {
				return err
			}
			for _, session := range sessions {
				session.DeletedAt = gorm.DeletedAt{
					Time:  time.Now(),
					Valid: true,
				}
				if err := tx.Save(session).Error; err != nil {
					return err
				}
			}

			contacts := make([]*model.UserContact, 0)
			if err := tx.Where("user_id = ? OR contact_id = ?", user.Uuid, user.Uuid).Find(&contacts).Error; err != nil {
				return err
			}
			for _, contact := range contacts {
				contact.DeletedAt = gorm.DeletedAt{
					Time:  time.Now(),
					Valid: true,
				}
				if err := tx.Save(contact).Error; err != nil {
					return err
				}
			}

			applies := make([]*model.ContactApply, 0)
			if err := tx.Where("user_id = ? OR contact_id = ?", user.Uuid, user.Uuid).Find(&applies).Error; err != nil {
				return err
			}
			for _, apply := range applies {
				apply.DeletedAt = gorm.DeletedAt{
					Time:  time.Now(),
					Valid: true,
				}
				if err := tx.Save(apply).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "删除用户成功", 0
}

func (u *UserInfoDao) GetUserInfo(uuid string) (string, *respond.GetUserInfoRespond, int) {
	user := &model.UserInfo{}
	err := u.gormDB.Where("uuid = ?", uuid).First(user).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	res := &respond.GetUserInfoRespond{
		Uuid:      user.Uuid,
		Telephone: user.Telephone,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Birthday:  user.Birthday,
		Email:     user.Email,
		Gender:    user.Gender,
		Signature: user.Signature,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}
	return "获取用户信息成功", res, 0
}

func (u *UserInfoDao) SetAdmin(uuidList []string, isAdmin int8) (string, int) {
	users := make([]*model.UserInfo, 0)
	err := u.gormDB.Where("uuid IN ?", uuidList).Find(&users).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	for _, user := range users {
		user.IsAdmin = isAdmin
		if err := u.gormDB.Save(user).Error; err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
	}
	return "设置管理员成功", 0
}
