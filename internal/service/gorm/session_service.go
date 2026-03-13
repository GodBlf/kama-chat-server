package gorm

import (
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
)

type SessionServiceInterface interface {
	CreateSession(req *request.CreateSessionRequest) (string, string, int)
	OpenSession(req *request.OpenSessionRequest) (string, string, int)
	GetUserSessionList(ownerId string) (string, []*respond.UserSessionListRespond, int)
	GetGroupSessionList(ownerId string) (string, []*respond.GroupSessionListRespond, int)
	DeleteSession(req *request.DeleteSessionRequest) (string, int)
	CheckOpenSessionAllowed(sendId string, receiveId string) (string, bool, int)
}
type SessionService struct {
	sessionDao dao.SessionDaoInterfacce
}

func NewSessionService(sessionDao dao.SessionDaoInterfacce) *SessionService {
	return &SessionService{
		sessionDao: sessionDao,
	}
}

func (s *SessionService) CreateSession(req *request.CreateSessionRequest) (string, string, int) {
	return s.sessionDao.CreateSession(req)
}

func (s *SessionService) OpenSession(req *request.OpenSessionRequest) (string, string, int) {
	return s.sessionDao.OpenSession(req)
}

func (s *SessionService) GetUserSessionList(ownerId string) (string, []*respond.UserSessionListRespond, int) {
	return s.sessionDao.GetUserSessionList(ownerId)
}

func (s *SessionService) GetGroupSessionList(ownerId string) (string, []*respond.GroupSessionListRespond, int) {
	return s.sessionDao.GetGroupSessionList(ownerId)
}

func (s *SessionService) DeleteSession(req *request.DeleteSessionRequest) (string, int) {
	return s.sessionDao.DeleteSession(req)
}

func (s *SessionService) CheckOpenSessionAllowed(sendId string, receiveId string) (string, bool, int) {
	return s.sessionDao.CheckOpenSessionAllowed(sendId, receiveId)
}
