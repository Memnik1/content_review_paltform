package content

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
)

func (s *ContentService) ListContents(ctx context.Context, limit, offset uint64) ([]*domain.Content, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return s.contentStore.List(ctx, limit, offset)
}
