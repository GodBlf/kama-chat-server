package dao

import (
	"fmt"
	"kama-chat-server/internal/config"

	"github.com/go-redis/redis/v8"
)

func NewRedisClient() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.GetConfig().RedisConfig.Host, config.GetConfig().RedisConfig.Port),
		Password: config.GetConfig().RedisConfig.Password,
		DB:       config.GetConfig().RedisConfig.Db,
	})
	return client
}
