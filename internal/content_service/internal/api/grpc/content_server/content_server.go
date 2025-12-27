package content_server

import (
	"context"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/service/content"
)

type contentService interface {
	GetContent(ctx context.Context, id string) (*domain.Content, error)
	UpdateStatus(ctx context.Context, id string, status domain.ContentStatus) error
}

type ContentServer struct {
	v1.UnimplementedContentServiceServer
	contentService contentService
}

func NewContentServer(
	contentService *content.ContentService,
) *ContentServer {
	return &ContentServer{
		contentService: contentService,
	}
}
