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
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/contact_apply/contact_apply_status_enum"
	"kama-chat-server/pkg/enum/contact/contact_status_enum"
	"kama-chat-server/pkg/enum/contact/contact_type_enum"
	"kama-chat-server/pkg/enum/group_info/group_status_enum"
	"kama-chat-server/pkg/enum/user_info/user_status_enum"
)

func newContactDaoWithSQLite(t *testing.T) (*dao.ContactDao, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	err = db.AutoMigrate(&model.UserInfo{}, &model.GroupInfo{}, &model.UserContact{}, &model.ContactApply{})
	require.NoError(t, err)

	contactDao, ok := dao.NewContactDao(db).(*dao.ContactDao)
	require.True(t, ok)

	return contactDao, db
}

func insertUserFixture(t *testing.T, db *gorm.DB, uuid string, status int8) *model.UserInfo {
	t.Helper()

	user := &model.UserInfo{
		Uuid:      uuid,
		Nickname:  "nick-" + uuid,
		Telephone: "13800000000",
		Email:     uuid + "@example.com",
		Avatar:    "avatar.png",
		Gender:    0,
		Signature: "signature",
		Password:  "123456",
		Birthday:  "20000101",
		CreatedAt: time.Now(),
		IsAdmin:   0,
		Status:    status,
	}
	require.NoError(t, db.Create(user).Error)
	return user
}

func insertContactApplyFixture(t *testing.T, db *gorm.DB, userID, contactID string, contactType int8) *model.ContactApply {
	t.Helper()

	apply := &model.ContactApply{
		Uuid:        "A" + userID + contactID,
		UserId:      userID,
		ContactId:   contactID,
		ContactType: contactType,
		Status:      contact_apply_status_enum.PENDING,
		Message:     "please add me",
		LastApplyAt: time.Now(),
	}
	require.NoError(t, db.Create(apply).Error)
	return apply
}

func insertGroupFixture(t *testing.T, db *gorm.DB, groupID, ownerID string, members []string, status int8) *model.GroupInfo {
	t.Helper()

	memberBytes, err := json.Marshal(members)
	require.NoError(t, err)

	group := &model.GroupInfo{
		Uuid:      groupID,
		Name:      "Go 学习群",
		Notice:    "welcome",
		Members:   memberBytes,
		MemberCnt: len(members),
		OwnerId:   ownerID,
		AddMode:   1,
		Avatar:    "group.png",
		Status:    status,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	require.NoError(t, db.Create(group).Error)
	return group
}

func TestContactDao_PassContactApply_UserSuccess(t *testing.T) {
	contactDao, db := newContactDaoWithSQLite(t)

	insertUserFixture(t, db, "U-owner", user_status_enum.NORMAL)
	insertUserFixture(t, db, "U-applicant", user_status_enum.NORMAL)
	insertContactApplyFixture(t, db, "U-applicant", "U-owner", contact_type_enum.USER)

	message, ret := contactDao.PassContactApply("U-owner", "U-applicant")

	assert.Equal(t, "已添加该联系人", message)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)

	var apply model.ContactApply
	require.NoError(t, db.Where("contact_id = ? AND user_id = ?", "U-owner", "U-applicant").First(&apply).Error)
	assert.Equal(t, int8(contact_apply_status_enum.AGREE), apply.Status)

	var contacts []model.UserContact
	require.NoError(t, db.Order("user_id ASC").Find(&contacts).Error)
	require.Len(t, contacts, 2)
	assert.Equal(t, "U-applicant", contacts[0].UserId)
	assert.Equal(t, "U-owner", contacts[0].ContactId)
	assert.Equal(t, int8(contact_status_enum.NORMAL), contacts[0].Status)
	assert.Equal(t, int8(contact_type_enum.USER), contacts[0].ContactType)
	assert.Equal(t, "U-owner", contacts[1].UserId)
	assert.Equal(t, "U-applicant", contacts[1].ContactId)
	assert.Equal(t, int8(contact_status_enum.NORMAL), contacts[1].Status)
	assert.Equal(t, int8(contact_type_enum.USER), contacts[1].ContactType)
}

func TestContactDao_PassContactApply_GroupSuccess(t *testing.T) {
	contactDao, db := newContactDaoWithSQLite(t)

	insertUserFixture(t, db, "U-owner", user_status_enum.NORMAL)
	insertUserFixture(t, db, "U-applicant", user_status_enum.NORMAL)
	insertGroupFixture(t, db, "G-study", "U-owner", []string{"U-owner"}, group_status_enum.NORMAL)
	insertContactApplyFixture(t, db, "U-applicant", "G-study", contact_type_enum.GROUP)

	message, ret := contactDao.PassContactApply("G-study", "U-applicant")

	assert.Equal(t, "已通过加群申请", message)
	assert.Equal(t, constants.JsonBackRetSuccess, ret)

	var apply model.ContactApply
	require.NoError(t, db.Where("contact_id = ? AND user_id = ?", "G-study", "U-applicant").First(&apply).Error)
	assert.Equal(t, int8(contact_apply_status_enum.AGREE), apply.Status)

	var contact model.UserContact
	require.NoError(t, db.Where("user_id = ? AND contact_id = ?", "U-applicant", "G-study").First(&contact).Error)
	assert.Equal(t, int8(contact_status_enum.NORMAL), contact.Status)
	assert.Equal(t, int8(contact_type_enum.GROUP), contact.ContactType)

	var group model.GroupInfo
	require.NoError(t, db.Where("uuid = ?", "G-study").First(&group).Error)
	assert.Equal(t, 2, group.MemberCnt)

	var members []string
	require.NoError(t, json.Unmarshal(group.Members, &members))
	assert.ElementsMatch(t, []string{"U-owner", "U-applicant"}, members)
}
