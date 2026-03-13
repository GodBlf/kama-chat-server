package dao

import (
	"encoding/json"
	"errors"
	"fmt"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/internal/model"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/contact_apply/contact_apply_status_enum"
	"kama-chat-server/pkg/enum/contact/contact_status_enum"
	"kama-chat-server/pkg/enum/contact/contact_type_enum"
	"kama-chat-server/pkg/enum/group_info/group_status_enum"
	"kama-chat-server/pkg/enum/user_info/user_status_enum"
	"kama-chat-server/pkg/util/random"
	"kama-chat-server/pkg/zlog"
	"time"

	"github.com/samber/lo"
	"gorm.io/gorm"
)

type ContactDaoInterface interface {
	GetUserList(ownerId string) (string, []*respond.MyUserListRespond, int)
	LoadMyJoinedGroup(ownerId string) (string, []respond.LoadMyJoinedGroupRespond, int)
	DeleteContact(ownerId, contactId string) (string, int)
	ApplyContact(req *request.ApplyContactRequest) (string, int)
	GetNewContactList(ownerId string) (string, []*respond.NewContactListRespond, int)
	BlackContact(ownerId, contactId string) (string, int)
	CancelBlackContact(ownerId, contactId string) (string, int)
	GetAddGroupList(groupId string) (string, []*respond.AddGroupListRespond, int)
	PassContactApply(ownerId string, contactId string) (string, int)
	RefuseContactApply(ownerId string, contactId string) (string, int)
	BlackApply(ownerId string, contactId string) (string, int)
}

type ContactDao struct {
	gormDB *gorm.DB
}

func NewContactDao(gormDB *gorm.DB) ContactDaoInterface {
	return &ContactDao{gormDB: gormDB}
}

// todo:DAG流处理
func (c *ContactDao) GetUserList(ownerId string) (string, []*respond.MyUserListRespond, int) {
	// 1. 获取联系人列表
	var users []*model.UserContact
	// 注意：Find 传 &users；created_at 确认下字段名
	err := c.gormDB.Order("created_at DESC").Where("user_id = ? AND status != 4", ownerId).Find(&users).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	// 如果没找到联系人，Find 不报错，users 长度为 0
	if len(users) == 0 {
		zlog.Info("无联系人")
		return "无联系人", nil, 0
	}

	// 2. 提取所有类型为 USER 的 ContactId
	uids := lo.FilterMap(users, func(item *model.UserContact, _ int) (string, bool) {
		if item.ContactType == contact_type_enum.USER {
			return item.ContactId, true
		}
		return "", false
	})

	if len(uids) == 0 {
		return "获取联系人成功", []*respond.MyUserListRespond{}, 0
	}

	// 3. 批量获取用户信息
	var userInfos []*model.UserInfo
	if err := c.gormDB.Where("uuid IN ?", uids).Find(&userInfos).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	// 4. 转为 Map 方便查询
	userMap := lo.KeyBy(userInfos, func(item *model.UserInfo) string {
		return item.Uuid
	})

	// 5. 组装结果 (使用 FilterMap 排除掉可能在 UserInfo 表里找不到的孤儿数据)
	ress := lo.FilterMap(uids, func(uid string, _ int) (*respond.MyUserListRespond, bool) {
		info, ok := userMap[uid]
		if !ok {
			return nil, false // 找不到用户信息则过滤掉，不往结果集塞 nil
		}
		return &respond.MyUserListRespond{
			UserId:   info.Uuid,
			UserName: info.Nickname,
			Avatar:   info.Avatar,
		}, true
	})

	return "获取联系人成功", ress, 0
}

// LoadMyJoinedGroup 获取我加入的群聊
func (c *ContactDao) LoadMyJoinedGroup(ownerId string) (string, []respond.LoadMyJoinedGroupRespond, int) {
	var contactList []model.UserContact

	// 1. 查询联系人列表（按时间倒序）
	if res := c.gormDB.Order("created_at DESC").Where("user_id = ? AND status != 6 AND status != 7", ownerId).Find(&contactList); res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			message := "目前不存在加入的群聊"
			zlog.Info(message)
			return message, nil, 0
		}
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	// 2. 提取群聊 ID 列表（使用 lo.FilterMap 同时过滤非群聊数据）
	groupIds := lo.FilterMap(contactList, func(contact model.UserContact, _ int) (string, bool) {
		if len(contact.ContactId) > 0 && contact.ContactId[0] == 'G' {
			return contact.ContactId, true
		}
		return "", false
	})

	if len(groupIds) == 0 {
		return "获取加入群成功", []respond.LoadMyJoinedGroupRespond{}, 0
	}

	// 3. 批量查询群聊信息（解决 N+1 性能问题，只需查 1 次数据库！）
	var groupList []model.GroupInfo
	if res := c.gormDB.Where("uuid IN ?", groupIds).Find(&groupList); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	// 4. 将群聊列表转换为 Map，方便后续按 ID 快速查找
	groupMap := lo.KeyBy(groupList, func(group model.GroupInfo) string {
		return group.Uuid
	})

	// 5. 组装返回结果（遍历原 groupIds 以保证原有 created_at DESC 的排序顺序）
	groupListRsp := lo.FilterMap(groupIds, func(gid string, _ int) (respond.LoadMyJoinedGroupRespond, bool) {
		group, exists := groupMap[gid]

		// 过滤条件：群存在，且群主不是自己
		if exists && group.OwnerId != ownerId {
			return respond.LoadMyJoinedGroupRespond{
				GroupId:   group.Uuid,
				GroupName: group.Name,
				Avatar:    group.Avatar,
			}, true
		}
		// 被删除的群或自己是群主的群，过滤掉
		return respond.LoadMyJoinedGroupRespond{}, false
	})

	return "获取加入群成功", groupListRsp, 0
}

func (c *ContactDao) DeleteContact(ownerId, contactId string) (string, int) {
	deleteat := gorm.DeletedAt{}
	deleteat.Time = time.Now()
	deleteat.Valid = true
	err := c.gormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", ownerId, contactId).Updates(
		map[string]any{
			"deleted_at": deleteat,
			"status":     contact_status_enum.DELETE,
		},
	).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	err = c.gormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", contactId, ownerId).Updates(
		map[string]any{
			"deleted_at": deleteat,
			"status":     contact_status_enum.BE_DELETE,
		},
	).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	err = c.gormDB.Model(&model.Session{}).Where("send_id = ? AND receive_id = ?", ownerId, contactId).Update("deleted_at", deleteat).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	err = c.gormDB.Model(&model.Session{}).Where("send_id = ? AND receive_id = ?", contactId, ownerId).Update("deleted_at", deleteat).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	// 删除历史申请记录，避免后续重新添加时命中旧状态。
	err = c.gormDB.Model(&model.ContactApply{}).Where("contact_id = ? AND user_id = ?", ownerId, contactId).Update("deleted_at", deleteat).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	err = c.gormDB.Model(&model.ContactApply{}).Where("contact_id = ? AND user_id = ?", contactId, ownerId).Update("deleted_at", deleteat).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	return "删除联系人成功", 0
}

func (c *ContactDao) ApplyContact(req *request.ApplyContactRequest) (string, int) {
	if req == nil || len(req.ContactId) == 0 {
		return "用户/群聊不存在", constants.JsonBackRetBadRequest
	}

	if req.ContactId[0] == 'U' {
		user := &model.UserInfo{}
		err := c.gormDB.Where("uuid = ?", req.ContactId).First(user).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				message := "用户不存在"
				zlog.Info(message)
				return message, constants.JsonBackRetBadRequest
			}
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
		}
		if user.Status == user_status_enum.DISABLE {
			message := "用户已被禁用"
			zlog.Info(message)
			return message, constants.JsonBackRetBadRequest
		}

		contactApply := &model.ContactApply{}
		err = c.gormDB.Where("contact_id = ? AND user_id = ?", req.ContactId, req.OwnerId).First(contactApply).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				contactApply.Uuid = fmt.Sprintf("A%s", random.GetNowAndLenRandomString(11))
				contactApply.UserId = req.OwnerId
				contactApply.ContactId = req.ContactId
				contactApply.ContactType = contact_type_enum.USER
				contactApply.Status = contact_apply_status_enum.PENDING
				contactApply.Message = req.Message
				contactApply.LastApplyAt = time.Now()
				if err = c.gormDB.Create(contactApply).Error; err != nil {
					zlog.Error(err.Error())
					return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
				}
			} else {
				zlog.Error(err.Error())
				return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
			}
		}

		if contactApply.Status == contact_apply_status_enum.BLACK {
			return "对方已将你拉黑", constants.JsonBackRetBadRequest
		}

		contactApply.LastApplyAt = time.Now()
		if err = c.gormDB.Save(contactApply).Error; err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
		}
		return "申请成功", constants.JsonBackRetSuccess
	}

	if req.ContactId[0] == 'G' {
		group := &model.GroupInfo{}
		err := c.gormDB.Where("uuid = ?", req.ContactId).First(group).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				message := "群聊不存在"
				zlog.Info(message)
				return message, constants.JsonBackRetBadRequest
			}
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
		}
		if group.Status == group_status_enum.DISABLE {
			message := "群聊已被禁用"
			zlog.Info(message)
			return message, constants.JsonBackRetBadRequest
		}

		contactApply := &model.ContactApply{}
		err = c.gormDB.Where("contact_id = ? AND user_id = ?", req.ContactId, req.OwnerId).First(contactApply).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				contactApply.Uuid = fmt.Sprintf("A%s", random.GetNowAndLenRandomString(11))
				contactApply.UserId = req.OwnerId
				contactApply.ContactId = req.ContactId
				contactApply.ContactType = contact_type_enum.GROUP
				contactApply.Status = contact_apply_status_enum.PENDING
				contactApply.Message = req.Message
				contactApply.LastApplyAt = time.Now()
				if err = c.gormDB.Create(contactApply).Error; err != nil {
					zlog.Error(err.Error())
					return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
				}
			} else {
				zlog.Error(err.Error())
				return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
			}
		}

		contactApply.LastApplyAt = time.Now()
		if err = c.gormDB.Save(contactApply).Error; err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
		}
		return "申请成功", constants.JsonBackRetSuccess
	}

	return "用户/群聊不存在", constants.JsonBackRetBadRequest
}

func (c *ContactDao) GetNewContactList(ownerId string) (string, []*respond.NewContactListRespond, int) {
	contacts := make([]*model.ContactApply, 0)
	if err := c.gormDB.Where("contact_id = ? AND status = ?", ownerId, contact_apply_status_enum.PENDING).Find(&contacts).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			message := "目前没有新的联系人申请"
			zlog.Info(message)
			return message, nil, 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	strs := lo.Map(contacts, func(item *model.ContactApply, index int) string {
		return item.UserId
	})
	users := make([]*model.UserInfo, 0)
	if err := c.gormDB.Where("uuid IN ?", strs).Find(&users).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	strUserMap := lo.KeyBy(users, func(item *model.UserInfo) string {
		return item.Uuid
	})
	responds := lo.FilterMap(contacts, func(item *model.ContactApply, index int) (*respond.NewContactListRespond, bool) {
		user, ok := strUserMap[item.UserId]
		if !ok {
			return nil, false
		}
		var msg string
		if item.Message == "" {
			msg = "申请理由:无"
		} else {
			msg = "申请理由:" + item.Message
		}
		return &respond.NewContactListRespond{
			ContactId:     user.Uuid,
			ContactName:   user.Nickname,
			ContactAvatar: user.Avatar,
			Message:       msg,
		}, true
	})

	return "获取新联系人列表成功", responds, 0
}

func (c *ContactDao) BlackContact(ownerId, contactId string) (string, int) {
	err := c.gormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", ownerId, contactId).
		Updates(map[string]any{
			"status":    contact_status_enum.BLACK,
			"update_at": time.Now(),
		}).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	err = c.gormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", contactId, ownerId).
		Updates(map[string]any{
			"status":    contact_status_enum.BE_BLACK,
			"update_at": time.Now(),
		}).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	//删除会话
	deleteat := gorm.DeletedAt{
		Time:  time.Now(),
		Valid: true,
	}
	err = c.gormDB.Model(&model.Session{}).
		Where("send_id = ? AND receive_id = ?", ownerId, contactId).
		Update("deleted_at", deleteat).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "拉黑成功", 0
}

func (c *ContactDao) CancelBlackContact(ownerId, contactId string) (string, int) {
	userContact := &model.UserContact{}
	if err := c.gormDB.Where("user_id = ? AND contact_id = ?", ownerId, contactId).First(userContact).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			message := "联系人不存在"
			zlog.Info(message)
			return message, -2
		}
	}
	if userContact.Status != contact_status_enum.BLACK {
		message := "非黑名单关系，无法取消"
		zlog.Info(message)
		return message, -2
	}
	beUserContact := &model.UserContact{}
	if err := c.gormDB.Where("user_id = ? AND contact_id = ?", contactId, ownerId).First(beUserContact).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			message := "联系人不存在"
			zlog.Info(message)
			return message, -2
		}
	}
	if beUserContact.Status != contact_status_enum.BE_BLACK {
		message := "联系人未被拉黑，无法取消"
		zlog.Info(message)
		return message, -2
	}
	userContact.Status = contact_status_enum.NORMAL
	beUserContact.Status = contact_status_enum.NORMAL
	if err := c.gormDB.Save(userContact).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	if err := c.gormDB.Save(beUserContact).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "取消拉黑成功", 0

}

func (c *ContactDao) GetAddGroupList(groupId string) (string, []*respond.AddGroupListRespond, int) {
	contacts := make([]*model.ContactApply, 0)
	if err := c.gormDB.Where("contact_id = ? AND status = ?", groupId, contact_apply_status_enum.PENDING).Find(&contacts).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			message := "目前没有新的群聊申请"
			zlog.Info(message)
			return message, nil, 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	strs := lo.FilterMap(contacts, func(item *model.ContactApply, index int) (string, bool) {
		return item.UserId, true
	})
	users := make([]*model.UserInfo, 0)
	if err := c.gormDB.Where("uuid IN ?", strs).Find(&users).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	strUserMap := lo.KeyBy(users, func(item *model.UserInfo) string {
		return item.Uuid
	})
	ress := lo.FilterMap(contacts, func(item *model.ContactApply, index int) (*respond.AddGroupListRespond, bool) {
		user, ok := strUserMap[item.UserId]
		if !ok {
			return nil, false
		}
		var msg string
		if item.Message == "" {
			msg = "申请理由:无"
		} else {
			msg = "申请理由:" + item.Message
		}
		return &respond.AddGroupListRespond{
			ContactId:     user.Uuid,
			ContactName:   user.Nickname,
			ContactAvatar: user.Avatar,
			Message:       msg,
		}, true
	})
	return "获取新群聊申请列表成功", ress, 0

}

func (c *ContactDao) RefuseContactApply(ownerId string, contactId string) (string, int) {
	contact := &model.ContactApply{}
	err := c.gormDB.Where("contact_id = ? AND user_id = ?", contactId, ownerId).First(contact).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	contact.Status = contact_apply_status_enum.REFUSE
	if err := c.gormDB.Save(contact).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	if ownerId[0] == 'U' {
		return "拒绝添加好友申请成功", 0
	} else {
		return "拒绝加入群聊申请成功", 0
	}
}

func (c *ContactDao) BlackApply(ownerId string, contactId string) (string, int) {
	ca := &model.ContactApply{}
	err := c.gormDB.Where("contact_id = ? AND user_id = ?", ownerId, contactId).First(ca).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	ca.Status = contact_apply_status_enum.BLACK
	if err := c.gormDB.Save(ca).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "拉黑申请成功", 0
}

func (c *ContactDao) PassContactApply(ownerId string, contactId string) (string, int) {
	if len(ownerId) == 0 || len(contactId) == 0 {
		return "申请记录不存在", constants.JsonBackRetBadRequest
	}

	contactApply := &model.ContactApply{}
	err := c.gormDB.Where("contact_id = ? AND user_id = ?", ownerId, contactId).First(contactApply).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			message := "申请记录不存在"
			zlog.Info(message)
			return message, constants.JsonBackRetBadRequest
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
	}

	switch contactApply.Status {
	case contact_apply_status_enum.AGREE:
		return "申请已通过", constants.JsonBackRetBadRequest
	case contact_apply_status_enum.REFUSE:
		return "申请已被拒绝", constants.JsonBackRetBadRequest
	case contact_apply_status_enum.BLACK:
		return "申请已被拉黑", constants.JsonBackRetBadRequest
	}

	now := time.Now()
	successMessage := "已添加该联系人"

	switch ownerId[0] {
	case 'U':
		user := &model.UserInfo{}
		err = c.gormDB.Where("uuid = ?", contactId).First(user).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				message := "用户不存在"
				zlog.Info(message)
				return message, constants.JsonBackRetBadRequest
			}
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
		}
		if user.Status == user_status_enum.DISABLE {
			message := "用户已被禁用"
			zlog.Info(message)
			return message, constants.JsonBackRetBadRequest
		}
	case 'G':
		group := &model.GroupInfo{}
		err = c.gormDB.Where("uuid = ?", ownerId).First(group).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				message := "群聊不存在"
				zlog.Info(message)
				return message, constants.JsonBackRetBadRequest
			}
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
		}
		if group.Status == group_status_enum.DISABLE {
			message := "群聊已被禁用"
			zlog.Info(message)
			return message, constants.JsonBackRetBadRequest
		}
		successMessage = "已通过加群申请"
	default:
		return "用户/群聊不存在", constants.JsonBackRetBadRequest
	}

	err = c.gormDB.Transaction(func(tx *gorm.DB) error {
		contactApply.Status = contact_apply_status_enum.AGREE
		if err := tx.Save(contactApply).Error; err != nil {
			return err
		}

		if ownerId[0] == 'U' {
			if err := upsertUserContact(tx, ownerId, contactId, contact_type_enum.USER, contact_status_enum.NORMAL, now); err != nil {
				return err
			}
			if err := upsertUserContact(tx, contactId, ownerId, contact_type_enum.USER, contact_status_enum.NORMAL, now); err != nil {
				return err
			}
			return nil
		}

		group := &model.GroupInfo{}
		if err := tx.Where("uuid = ?", ownerId).First(group).Error; err != nil {
			return err
		}
		if err := upsertUserContact(tx, contactId, ownerId, contact_type_enum.GROUP, contact_status_enum.NORMAL, now); err != nil {
			return err
		}

		members := make([]string, 0)
		if len(group.Members) > 0 {
			if err := json.Unmarshal(group.Members, &members); err != nil {
				return err
			}
		}
		if !lo.Contains(members, contactId) {
			members = append(members, contactId)
			marshal, err := json.Marshal(members)
			if err != nil {
				return err
			}
			group.Members = marshal
			group.MemberCnt = len(members)
			group.UpdatedAt = now
			if err := tx.Save(group).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, constants.JsonBackRetFailure
	}

	return successMessage, constants.JsonBackRetSuccess
}

func upsertUserContact(tx *gorm.DB, userId, contactId string, contactType, status int8, now time.Time) error {
	userContact := &model.UserContact{}
	err := tx.Unscoped().Where("user_id = ? AND contact_id = ?", userId, contactId).First(userContact).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&model.UserContact{
				UserId:      userId,
				ContactId:   contactId,
				ContactType: contactType,
				Status:      status,
				CreatedAt:   now,
				UpdateAt:    now,
			}).Error
		}
		return err
	}

	return tx.Unscoped().Model(&model.UserContact{}).Where("id = ?", userContact.Id).Updates(map[string]any{
		"contact_type": contactType,
		"status":       status,
		"update_at":    now,
		"deleted_at":   nil,
	}).Error
}
