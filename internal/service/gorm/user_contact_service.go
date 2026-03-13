package gorm

import (
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
)

type ContactServiceInterface interface {
	GetUserList(req *request.OwnlistRequest) (string, []*respond.MyUserListRespond, int)
	LoadMyJoinedGroup(req *request.OwnlistRequest) (string, []respond.LoadMyJoinedGroupRespond, int)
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
type ContactService struct {
	contactDao dao.ContactDaoInterface
}

func NewContactService(contactDao dao.ContactDaoInterface) *ContactService {
	return &ContactService{
		contactDao: contactDao,
	}
}

func (c *ContactService) GetUserList(req *request.OwnlistRequest) (string, []*respond.MyUserListRespond, int) {
	return c.contactDao.GetUserList(req.OwnerId)
}
func (c *ContactService) LoadMyJoinedGroup(req *request.OwnlistRequest) (string, []respond.LoadMyJoinedGroupRespond, int) {
	return c.contactDao.LoadMyJoinedGroup(req.OwnerId)
}

func (c *ContactService) DeleteContact(ownerId, contactId string) (string, int) {
	return c.contactDao.DeleteContact(ownerId, contactId)
}

func (c *ContactService) ApplyContact(req *request.ApplyContactRequest) (string, int) {
	return c.contactDao.ApplyContact(req)

}
func (c *ContactService) GetNewContactList(ownerId string) (string, []*respond.NewContactListRespond, int) {
	return c.contactDao.GetNewContactList(ownerId)

}

func (c *ContactService) BlackContact(ownerId, contactId string) (string, int) {
	return c.contactDao.BlackContact(ownerId, contactId)
}

func (c *ContactService) CancelBlackContact(ownerId, contactId string) (string, int) {
	return c.contactDao.CancelBlackContact(ownerId, contactId)
}

func (c *ContactService) GetAddGroupList(groupId string) (string, []*respond.AddGroupListRespond, int) {
	return c.contactDao.GetAddGroupList(groupId)
}

func (c *ContactService) PassContactApply(ownerId string, contactId string) (string, int) {
	return c.contactDao.PassContactApply(ownerId, contactId)
}

func (c *ContactService) RefuseContactApply(ownerId string, contactId string) (string, int) {
	return c.contactDao.RefuseContactApply(ownerId, contactId)
}

func (c *ContactService) BlackApply(ownerId string, contactId string) (string, int) {
	return c.contactDao.BlackApply(ownerId, contactId)
}
