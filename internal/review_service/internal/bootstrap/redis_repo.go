package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/redis"
	redisClient "github.com/redis/go-redis/v9"
)

func InitCacheRepository(client *redisClient.Client) *redis.RedisCacheRepository {
	return redis.NewRedisCacheRepository(client)
}

