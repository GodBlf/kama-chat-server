package kama_chat_server

import (
	"fmt"
	"kama-chat-server/internal/model"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestTmp(t *testing.T) {
	info := model.UserInfo{
		Id:        0,
		Uuid:      "",
		Nickname:  "",
		Telephone: "",
		Email:     "",
		Avatar:    "",
		Gender:    0,
		Signature: "",
		Password:  "",
		Birthday:  "",
		CreatedAt: time.Time{},
		DeletedAt: gorm.DeletedAt{},
		IsAdmin:   0,
		Status:    0,
	}
	fmt.Println(info.CreatedAt)
}
