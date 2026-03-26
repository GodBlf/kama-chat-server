package test

import (
	"context"
	"kama-chat-server/internal/dao"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewRedisDao(t *testing.T) {
	redisDao := dao.NewRedisDao()
	assert.NotNil(t, redisDao)
}

func TestRedis(t *testing.T) {
	client := dao.NewRedisClient()
	ctx := context.Background()
	err := client.Ping(ctx).Err()
	assert.NoError(t, err)
}
