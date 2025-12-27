package content

import (
	"context"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/storage/kafka"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/storage/postgres"
)

type ContentStore interface {
	Create(ctx context.Context, content *domain.Content) error
	GetByID(ctx context.Context, id string) (*domain.Content, error)
	List(ctx context.Context, limit, offset uint64) ([]*domain.Content, error)
	UpdateStatus(ctx context.Context, id string, status domain.ContentStatus) error
}

type EventPublisher interface {
	PublishContentCreated(ctx context.Context, event *v1.ContentCreated) error
}

type ContentService struct {
	contentStore ContentStore
	publisher    EventPublisher
}

func NewContentService(
	contentStore *postgres.Postgres,
	publisher *kafka.Producer,
) *ContentService {
	return &ContentService{
		contentStore: contentStore,
		publisher:    publisher,
	}
}
