package test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
)

func newGroupInfoDaoWithSQLite(t *testing.T) (*dao.GroupInfoDao, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	err = db.AutoMigrate(&model.GroupInfo{}, &model.UserInfo{})
	require.NoError(t, err)

	groupInfoDao, ok := dao.NewGroupInfoDao(db).(*dao.GroupInfoDao)
	require.True(t, ok)

	return groupInfoDao, db
}

func insertGroupInfoFixture(t *testing.T, db *gorm.DB, groupID string, members json.RawMessage) *model.GroupInfo {
	t.Helper()

	group := &model.GroupInfo{
		Uuid:      groupID,
		Name:      "Go 学习群",
		Notice:    "欢迎加入",
		Members:   members,
		MemberCnt: 2,
		OwnerId:   "u-owner",
		AddMode:   0,
		Avatar:    "group.png",
		Status:    0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	require.NoError(t, db.Create(group).Error)
	return group
}

func insertUserInfoForGroupFixture(t *testing.T, db *gorm.DB, uuid, nickname, avatar string) *model.UserInfo {
	t.Helper()

	user := &model.UserInfo{
		Uuid:      uuid,
		Nickname:  nickname,
		Telephone: "13800000000",
		Email:     uuid + "@example.com",
		Avatar:    avatar,
		Gender:    0,
		Signature: "signature",
		Password:  "123456",
		Birthday:  "20000101",
		CreatedAt: time.Now(),
		IsAdmin:   0,
		Status:    0,
	}
	require.NoError(t, db.Create(user).Error)
	return user
}

func TestGroupInfoDao_GetGroupMemberList_GroupNotFound(t *testing.T) {
	groupInfoDao, _ := newGroupInfoDaoWithSQLite(t)

	msg, members, code := groupInfoDao.GetGroupMemberList(&request.GetGroupMemberListRequest{
		GroupId: "not-exist",
	})

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Nil(t, members)
	assert.Equal(t, -1, code)
}

func TestGroupInfoDao_GetGroupMemberList_InvalidMembersJSON(t *testing.T) {
	groupInfoDao, db := newGroupInfoDaoWithSQLite(t)
	insertGroupInfoFixture(t, db, "g-1", json.RawMessage("{"))

	msg, members, code := groupInfoDao.GetGroupMemberList(&request.GetGroupMemberListRequest{
		GroupId: "g-1",
	})

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Nil(t, members)
	assert.Equal(t, -1, code)
}

func TestGroupInfoDao_GetGroupMemberList_MemberUserNotFound(t *testing.T) {
	groupInfoDao, db := newGroupInfoDaoWithSQLite(t)
	insertGroupInfoFixture(t, db, "g-1", json.RawMessage(`["u-1"]`))

	msg, members, code := groupInfoDao.GetGroupMemberList(&request.GetGroupMemberListRequest{
		GroupId: "g-1",
	})

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Nil(t, members)
	assert.Equal(t, -1, code)
}

func TestGroupInfoDao_GetGroupMemberList_Success(t *testing.T) {
	groupInfoDao, db := newGroupInfoDaoWithSQLite(t)
	insertUserInfoForGroupFixture(t, db, "u-1", "张三", "avatar-1.png")
	insertUserInfoForGroupFixture(t, db, "u-2", "李四", "avatar-2.png")
	insertGroupInfoFixture(t, db, "g-1", json.RawMessage(`["u-2","u-1"]`))

	msg, members, code := groupInfoDao.GetGroupMemberList(&request.GetGroupMemberListRequest{
		GroupId: "g-1",
	})

	assert.Equal(t, "获取成功", msg)
	assert.Equal(t, 0, code)
	if assert.Len(t, members, 2) {
		assert.Equal(t, "u-2", members[0].UserId)
		assert.Equal(t, "李四", members[0].Nickname)
		assert.Equal(t, "avatar-2.png", members[0].Avatar)
		assert.Equal(t, "u-1", members[1].UserId)
		assert.Equal(t, "张三", members[1].Nickname)
		assert.Equal(t, "avatar-1.png", members[1].Avatar)
	}
}
