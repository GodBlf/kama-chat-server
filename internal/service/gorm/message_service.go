package gorm

import (
	"fmt"
	"kama-chat-server/internal/config"
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/pkg/constants"
	"kama-chat-server/pkg/zlog"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type MessageServiceInterface interface {
	GetMessageList(req *request.GetMessageListRequest) (string, []*respond.GetMessageListRespond, int)
	GetGroupMessageList(req *request.GetGroupMessageListRequest) (string, []*respond.GetGroupMessageListRespond, int)
	UploadAvatar(c *gin.Context) (string, int)
	UploadFile(c *gin.Context) (string, int)
}

type MessageService struct {
	MessageDao dao.MessageDaoInterface
}

func NewMessageService(messageDao dao.MessageDaoInterface) *MessageService {
	return &MessageService{MessageDao: messageDao}
}

func (m *MessageService) GetMessageList(req *request.GetMessageListRequest) (string, []*respond.GetMessageListRespond, int) {
	return m.MessageDao.GetMessageList(req)
}

func (m *MessageService) GetGroupMessageList(req *request.GetGroupMessageListRequest) (string, []*respond.GetGroupMessageListRespond, int) {
	return m.MessageDao.GetGroupMessageList(req.GroupId)
}

func (m *MessageService) UploadAvatar(c *gin.Context) (string, int) {
	if err := c.Request.ParseMultipartForm(constants.FILE_MAX_SIZE); err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	mForm := c.Request.MultipartForm
	for key, _ := range mForm.File {
		file, fileHeader, err := c.Request.FormFile(key)
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		defer file.Close()
		zlog.Info(fmt.Sprintf("文件名：%s，文件大小：%d", fileHeader.Filename, fileHeader.Size))
		// 原来Filename应该是213451545.xxx，将Filename修改为avatar_ownerId.xxx
		ext := filepath.Ext(fileHeader.Filename)
		zlog.Info(ext)
		localFileName := config.GetConfig().StaticAvatarPath + "/" + fileHeader.Filename
		// 假设 fileHeader 是通过 c.FormFile("file") 获取到的
		if err := c.SaveUploadedFile(fileHeader, localFileName); err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		zlog.Info("完成文件上传")
	}
	return "上传成功", 0
}

func (m *MessageService) UploadFile(c *gin.Context) (string, int) {
	err := c.Request.ParseMultipartForm(constants.FILE_MAX_SIZE)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	fomrs := c.Request.MultipartForm
	for key, _ := range fomrs.File {
		file, header, err := c.Request.FormFile(key)
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		defer file.Close()
		zlog.Info(fmt.Sprintf("文件名：%s，文件大小：%d", header.Filename, header.Size))
		ext := filepath.Ext(header.Filename)
		zlog.Info(ext)
		localFileName := config.GetConfig().StaticFilePath + "/" + header.Filename
		err = c.SaveUploadedFile(header, localFileName)
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		zlog.Info("完成文件上传")
	}
	return "上传成功", 0
}
