package test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"kama-chat-server/internal/config"
	"kama-chat-server/internal/dto/request"
	"kama-chat-server/internal/dto/respond"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/mocks"
	"kama-chat-server/pkg/constants"
)

func newMultipartRequestContext(t *testing.T, target, fieldName, filename string, content []byte) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile(fieldName, filename)
	assert.NoError(t, err)
	_, err = part.Write(content)
	assert.NoError(t, err)
	assert.NoError(t, writer.Close())

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, target, body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	ctx.Request = req
	return ctx, recorder
}

func newNonMultipartContext(target string) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(`{"ok":true}`))
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, recorder
}

func setStaticPathsForTest(t *testing.T, avatarPath, filePath string) {
	t.Helper()

	cfg := config.GetConfig()
	oldAvatarPath := cfg.StaticAvatarPath
	oldFilePath := cfg.StaticFilePath
	cfg.StaticAvatarPath = avatarPath
	cfg.StaticFilePath = filePath
	t.Cleanup(func() {
		cfg.StaticAvatarPath = oldAvatarPath
		cfg.StaticFilePath = oldFilePath
	})
}

func TestMessageService_GetMessageList_UsesRequest(t *testing.T) {
	messageDao := mocks.NewMessageDaoInterface(t)
	service := gorm.NewMessageService(messageDao)
	req := &request.GetMessageListRequest{
		UserOneId: "u-1",
		UserTwoId: "u-2",
	}
	expected := []*respond.GetMessageListRespond{{
		SendId:    "u-1",
		ReceiveId: "u-2",
		Content:   "hello",
	}}

	messageDao.On(
		"GetMessageList",
		mock.MatchedBy(func(input *request.GetMessageListRequest) bool {
			return input != nil && input.UserOneId == req.UserOneId && input.UserTwoId == req.UserTwoId
		}),
	).Return("获取聊天记录成功", expected, constants.JsonBackRetSuccess).Once()

	msg, resList, code := service.GetMessageList(req)

	assert.Equal(t, "获取聊天记录成功", msg)
	assert.Equal(t, expected, resList)
	assert.Equal(t, constants.JsonBackRetSuccess, code)
}

func TestMessageService_GetGroupMessageList_UsesGroupIDFromRequest(t *testing.T) {
	messageDao := mocks.NewMessageDaoInterface(t)
	service := gorm.NewMessageService(messageDao)
	req := &request.GetGroupMessageListRequest{GroupId: "g-1"}
	expected := []*respond.GetGroupMessageListRespond{{
		SendId:    "u-1",
		ReceiveId: "g-1",
		Content:   "group hello",
	}}

	messageDao.On("GetGroupMessageList", req.GroupId).
		Return("获取群聊记录成功", expected, constants.JsonBackRetSuccess).
		Once()

	msg, resList, code := service.GetGroupMessageList(req)

	assert.Equal(t, "获取群聊记录成功", msg)
	assert.Equal(t, expected, resList)
	assert.Equal(t, constants.JsonBackRetSuccess, code)
}

func TestMessageService_UploadAvatar_ParseMultipartError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := gorm.NewMessageService(nil)
	ctx, _ := newNonMultipartContext("/api/v1/message/uploadAvatar")

	msg, code := service.UploadAvatar(ctx)

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Equal(t, -1, code)
}

func TestMessageService_UploadAvatar_SaveUploadedFileError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := gorm.NewMessageService(nil)
	blockedPath := filepath.Join(t.TempDir(), "avatars-blocker")
	assert.NoError(t, os.WriteFile(blockedPath, []byte("blocked"), 0o644))
	setStaticPathsForTest(t, blockedPath, filepath.Join(t.TempDir(), "files"))
	ctx, _ := newMultipartRequestContext(t, "/api/v1/message/uploadAvatar", "file", "avatar.png", []byte("avatar-content"))

	msg, code := service.UploadAvatar(ctx)

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Equal(t, -1, code)
	_, err := os.Stat(filepath.Join(blockedPath, "avatar.png"))
	assert.Error(t, err)
}

func TestMessageService_UploadAvatar_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := gorm.NewMessageService(nil)
	avatarDir := filepath.Join(t.TempDir(), "avatars")
	assert.NoError(t, os.MkdirAll(avatarDir, 0o755))
	setStaticPathsForTest(t, avatarDir, filepath.Join(t.TempDir(), "files"))
	ctx, _ := newMultipartRequestContext(t, "/api/v1/message/uploadAvatar", "file", "avatar.png", []byte("avatar-content"))

	msg, code := service.UploadAvatar(ctx)

	assert.Equal(t, "上传成功", msg)
	assert.Equal(t, 0, code)
	content, err := os.ReadFile(filepath.Join(avatarDir, "avatar.png"))
	assert.NoError(t, err)
	assert.Equal(t, []byte("avatar-content"), content)
}

func TestMessageService_UploadFile_ParseMultipartError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := gorm.NewMessageService(nil)
	ctx, _ := newNonMultipartContext("/api/v1/message/uploadFile")

	msg, code := service.UploadFile(ctx)

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Equal(t, -1, code)
}

func TestMessageService_UploadFile_SaveUploadedFileError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := gorm.NewMessageService(nil)
	blockedPath := filepath.Join(t.TempDir(), "files-blocker")
	assert.NoError(t, os.WriteFile(blockedPath, []byte("blocked"), 0o644))
	setStaticPathsForTest(t, filepath.Join(t.TempDir(), "avatars"), blockedPath)
	ctx, _ := newMultipartRequestContext(t, "/api/v1/message/uploadFile", "file", "report.txt", []byte("file-content"))

	msg, code := service.UploadFile(ctx)

	assert.Equal(t, constants.SYSTEM_ERROR, msg)
	assert.Equal(t, -1, code)
	_, err := os.Stat(filepath.Join(blockedPath, "report.txt"))
	assert.Error(t, err)
}

func TestMessageService_UploadFile_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := gorm.NewMessageService(nil)
	fileDir := filepath.Join(t.TempDir(), "files")
	assert.NoError(t, os.MkdirAll(fileDir, 0o755))
	setStaticPathsForTest(t, filepath.Join(t.TempDir(), "avatars"), fileDir)
	ctx, _ := newMultipartRequestContext(t, "/api/v1/message/uploadFile", "file", "report.txt", []byte("file-content"))

	msg, code := service.UploadFile(ctx)

	assert.Equal(t, "上传成功", msg)
	assert.Equal(t, 0, code)
	content, err := os.ReadFile(filepath.Join(fileDir, "report.txt"))
	assert.NoError(t, err)
	assert.Equal(t, []byte("file-content"), content)
}
