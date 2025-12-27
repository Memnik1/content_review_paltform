package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/service/content_service"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/service/review_service"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/mongo"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/redis"
)

func InitReviewService(
	reviewRepo *mongo.MongoReviewStorage,
	cacheRepo *redis.RedisCacheRepository,
	contentClient *content_service.ContentService,
) *review_service.ReviewService {
	return review_service.NewReviewService(
		reviewRepo,
		cacheRepo,
		contentClient,
	)
}
