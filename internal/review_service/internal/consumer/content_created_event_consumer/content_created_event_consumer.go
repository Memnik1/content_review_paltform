package content_created_event_consumer

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/service/content_service"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/service/review_service"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/kafka"
)

type reviewService interface {
	ReviewContent(ctx context.Context, content *domain.ContentData) (*domain.Review, error)
}

type contentService interface {
	GetContent(ctx context.Context, contentID string) (*domain.ContentData, error)
}

type messageConsumer interface {
	Consume(ctx context.Context, handler func(domain.Message) error) error
}

type ContentCreatedEventConsumer struct {
	reviewService   reviewService
	contentClient   contentService
	messageConsumer messageConsumer
}

func NewContentCreatedEventConsumer(
	reviewService *review_service.ReviewService,
	contentClient *content_service.ContentService,
	messageConsumer *kafka.Consumer,
) *ContentCreatedEventConsumer {
	return &ContentCreatedEventConsumer{
		reviewService:   reviewService,
		contentClient:   contentClient,
		messageConsumer: messageConsumer,
	}
}
