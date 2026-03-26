package test

import (
	"github.com/glebarez/sqlite"
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newUserInfoDaoWithSQLite(t *testing.T) (*dao.UserInfoDao, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	err = db.AutoMigrate(&model.UserInfo{})
	require.NoError(t, err)

	err = db.AutoMigrate(&model.Session{})
	require.NoError(t, err)

	err = db.AutoMigrate(&model.UserContact{})
	require.NoError(t, err)

	err = db.AutoMigrate(&model.ContactApply{})
	require.NoError(t, err)

	return dao.NewUserInfoDao(db, nil), db
}

func insertUserInfoFixture(t *testing.T, db *gorm.DB, uuid string) *model.UserInfo {
	t.Helper()

	user := &model.UserInfo{
		Uuid:      uuid,
		Nickname:  "origin-name",
		Telephone: "13800000001",
		Email:     "origin@example.com",
		Avatar:    "origin-avatar.png",
		Gender:    0,
		Signature: "origin-signature",
		Password:  "123456",
		Birthday:  "20000101",
		CreatedAt: time.Now(),
		IsAdmin:   0,
		Status:    0,
	}
	err := db.Create(user).Error
	require.NoError(t, err)
	return user
}

func TestUserInfoDao_UpdateUserInfo_UserNotFound(t *testing.T) {
	uiDao, _ := newUserInfoDaoWithSQLite(t)

	msg, code := uiDao.UpdateUserInfo(&request.UpdateUserInfoRequest{
		Uuid:     "not-exist",
		Nickname: "new-name",
	})

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Equal(t, -1, code)
}

func TestUserInfoDao_UpdateUserInfo_Success_PartialUpdate(t *testing.T) {
	uiDao, db := newUserInfoDaoWithSQLite(t)
	user := insertUserInfoFixture(t, db, "u-1")

	msg, code := uiDao.UpdateUserInfo(&request.UpdateUserInfoRequest{
		Uuid:      user.Uuid,
		Nickname:  "new-name",
		Signature: "new-signature",
	})

	assert.Equal(t, "修改用户信息成功", msg)
	assert.Equal(t, 0, code)

	updated := &model.UserInfo{}
	err := db.First(updated, "uuid = ?", user.Uuid).Error
	require.NoError(t, err)

	assert.Equal(t, "new-name", updated.Nickname)
	assert.Equal(t, "new-signature", updated.Signature)
	assert.Equal(t, user.Email, updated.Email)
	assert.Equal(t, user.Birthday, updated.Birthday)
	assert.Equal(t, user.Avatar, updated.Avatar)
}

func TestUserInfoDao_UpdateUserInfo_SaveError(t *testing.T) {
	uiDao, db := newUserInfoDaoWithSQLite(t)
	user := insertUserInfoFixture(t, db, "u-2")

	err := db.Exec("PRAGMA query_only = ON").Error
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Exec("PRAGMA query_only = OFF").Error
	})

	msg, code := uiDao.UpdateUserInfo(&request.UpdateUserInfoRequest{
		Uuid:     user.Uuid,
		Nickname: "new-name",
	})

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Equal(t, -1, code)
}
