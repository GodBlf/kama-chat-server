package test

import (
	"kama-chat-server/internal/dao"
	"testing"
)

func TestGormDB(t *testing.T) {
	db := dao.NewGormDB()
	err := db.Error
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
}
