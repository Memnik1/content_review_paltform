package review_service

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/mongo"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/redis"
)

type reviewStore interface {
	Create(ctx context.Context, review *domain.Review) error
	GetByContentID(ctx context.Context, contentID string) (*domain.Review, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Review, error)
}

type cacheRepository interface {
	GetBannedWords(ctx context.Context) ([]string, error)
	SetBannedWords(ctx context.Context, words []string) error
	IsCached(ctx context.Context) bool
}

type contentServiceClient interface {
	GetContent(ctx context.Context, contentID string) (*domain.ContentData, error)
	UpdateStatus(ctx context.Context, contentID string, status string) error
}

type ReviewService struct {
	reviewStore   reviewStore
	cacheRepo     cacheRepository
	contentClient contentServiceClient
}

func NewReviewService(
	reviewStore *mongo.MongoReviewStorage,
	cacheRepo *redis.RedisCacheRepository,
	contentClient contentServiceClient,
) *ReviewService {
	return &ReviewService{
		reviewStore:   reviewStore,
		cacheRepo:     cacheRepo,
		contentClient: contentClient,
	}
}
