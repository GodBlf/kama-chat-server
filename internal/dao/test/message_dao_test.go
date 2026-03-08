package test

import (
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

func newMessageDaoWithSQLite(t *testing.T) (*dao.MessageDao, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	err = db.AutoMigrate(&model.Message{})
	require.NoError(t, err)

	return dao.NewMessageDao(db), db
}

func insertMessageFixture(t *testing.T, db *gorm.DB, msg *model.Message) *model.Message {
	t.Helper()
	require.NoError(t, db.Create(msg).Error)
	return msg
}

func TestMessageDao_GetMessageList_QueryError(t *testing.T) {
	messageDao, db := newMessageDaoWithSQLite(t)
	require.NoError(t, db.Migrator().DropTable(&model.Message{}))

	msg, resList, code := messageDao.GetMessageList(&request.GetMessageListRequest{
		UserOneId: "u-1",
		UserTwoId: "u-2",
	})

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Nil(t, resList)
	assert.Equal(t, -1, code)
}

func TestMessageDao_GetMessageList_Success(t *testing.T) {
	messageDao, db := newMessageDaoWithSQLite(t)

	lateTime := time.Date(2026, 3, 8, 10, 1, 0, 0, time.Local)
	earlyTime := time.Date(2026, 3, 8, 9, 59, 0, 0, time.Local)

	insertMessageFixture(t, db, &model.Message{
		Uuid:       "msg-1",
		SessionId:  "s-1",
		Type:       0,
		Content:    "later message",
		SendId:     "u-1",
		SendName:   "张三",
		SendAvatar: "avatar-1.png",
		ReceiveId:  "u-2",
		FileType:   "",
		FileName:   "",
		FileSize:   "",
		Status:     1,
		CreatedAt:  lateTime,
	})
	insertMessageFixture(t, db, &model.Message{
		Uuid:       "msg-2",
		SessionId:  "s-1",
		Type:       2,
		Content:    "",
		Url:        "https://example.com/file.txt",
		SendId:     "u-2",
		SendName:   "李四",
		SendAvatar: "avatar-2.png",
		ReceiveId:  "u-1",
		FileType:   "txt",
		FileName:   "file.txt",
		FileSize:   "12KB",
		Status:     1,
		CreatedAt:  earlyTime,
	})
	insertMessageFixture(t, db, &model.Message{
		Uuid:       "msg-3",
		SessionId:  "s-2",
		Type:       0,
		Content:    "ignored message",
		SendId:     "u-3",
		SendName:   "王五",
		SendAvatar: "avatar-3.png",
		ReceiveId:  "u-1",
		Status:     1,
		CreatedAt:  time.Date(2026, 3, 8, 10, 2, 0, 0, time.Local),
	})

	msg, resList, code := messageDao.GetMessageList(&request.GetMessageListRequest{
		UserOneId: "u-1",
		UserTwoId: "u-2",
	})

	assert.Equal(t, "获取聊天记录成功", msg)
	assert.Equal(t, 0, code)
	if assert.Len(t, resList, 2) {
		assert.Equal(t, "u-2", resList[0].SendId)
		assert.Equal(t, "李四", resList[0].SendName)
		assert.Equal(t, "avatar-2.png", resList[0].SendAvatar)
		assert.Equal(t, "u-1", resList[0].ReceiveId)
		assert.Equal(t, "", resList[0].Content)
		assert.Equal(t, "https://example.com/file.txt", resList[0].Url)
		assert.Equal(t, int8(2), resList[0].Type)
		assert.Equal(t, "txt", resList[0].FileType)
		assert.Equal(t, "file.txt", resList[0].FileName)
		assert.Equal(t, "12KB", resList[0].FileSize)
		assert.Equal(t, "2026-03-08 09:59:00", resList[0].CreatedAt)

		assert.Equal(t, "u-1", resList[1].SendId)
		assert.Equal(t, "张三", resList[1].SendName)
		assert.Equal(t, "avatar-1.png", resList[1].SendAvatar)
		assert.Equal(t, "u-2", resList[1].ReceiveId)
		assert.Equal(t, "later message", resList[1].Content)
		assert.Equal(t, "", resList[1].Url)
		assert.Equal(t, int8(0), resList[1].Type)
		assert.Equal(t, "", resList[1].FileType)
		assert.Equal(t, "", resList[1].FileName)
		assert.Equal(t, "", resList[1].FileSize)
		assert.Equal(t, "2026-03-08 10:01:00", resList[1].CreatedAt)
	}
}

func TestMessageDao_GetGroupMessageList_QueryError(t *testing.T) {
	messageDao, db := newMessageDaoWithSQLite(t)
	require.NoError(t, db.Migrator().DropTable(&model.Message{}))

	msg, resList, code := messageDao.GetGroupMessageList("g-1")

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Nil(t, resList)
	assert.Equal(t, -1, code)
}

func TestMessageDao_GetGroupMessageList_Success(t *testing.T) {
	messageDao, db := newMessageDaoWithSQLite(t)

	insertMessageFixture(t, db, &model.Message{
		Uuid:       "gmsg-1",
		SessionId:  "gs-1",
		Type:       0,
		Content:    "大家好",
		SendId:     "u-1",
		SendName:   "张三",
		SendAvatar: "avatar-1.png",
		ReceiveId:  "g-1",
		Status:     1,
		CreatedAt:  time.Date(2026, 3, 8, 11, 1, 0, 0, time.Local),
	})
	insertMessageFixture(t, db, &model.Message{
		Uuid:       "gmsg-2",
		SessionId:  "gs-1",
		Type:       1,
		Content:    "",
		Url:        "voice.amr",
		SendId:     "u-2",
		SendName:   "李四",
		SendAvatar: "avatar-2.png",
		ReceiveId:  "g-1",
		Status:     1,
		CreatedAt:  time.Date(2026, 3, 8, 11, 0, 0, 0, time.Local),
	})
	insertMessageFixture(t, db, &model.Message{
		Uuid:       "gmsg-3",
		SessionId:  "gs-2",
		Type:       0,
		Content:    "ignore me",
		SendId:     "u-3",
		SendName:   "王五",
		SendAvatar: "avatar-3.png",
		ReceiveId:  "g-2",
		Status:     1,
		CreatedAt:  time.Date(2026, 3, 8, 11, 2, 0, 0, time.Local),
	})

	msg, resList, code := messageDao.GetGroupMessageList("g-1")

	assert.Equal(t, "获取群聊记录成功", msg)
	assert.Equal(t, 0, code)
	if assert.Len(t, resList, 2) {
		assert.Equal(t, "u-2", resList[0].SendId)
		assert.Equal(t, "李四", resList[0].SendName)
		assert.Equal(t, "avatar-2.png", resList[0].SendAvatar)
		assert.Equal(t, "g-1", resList[0].ReceiveId)
		assert.Equal(t, "", resList[0].Content)
		assert.Equal(t, "voice.amr", resList[0].Url)
		assert.Equal(t, int8(1), resList[0].Type)
		assert.Equal(t, "2026-03-08 11:00:00", resList[0].CreatedAt)

		assert.Equal(t, "u-1", resList[1].SendId)
		assert.Equal(t, "张三", resList[1].SendName)
		assert.Equal(t, "avatar-1.png", resList[1].SendAvatar)
		assert.Equal(t, "g-1", resList[1].ReceiveId)
		assert.Equal(t, "大家好", resList[1].Content)
		assert.Equal(t, "", resList[1].Url)
		assert.Equal(t, int8(0), resList[1].Type)
		assert.Equal(t, "2026-03-08 11:01:00", resList[1].CreatedAt)
	}
}
