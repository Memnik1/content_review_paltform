package review_service

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
)

func (s *ReviewService) ListReviews(ctx context.Context, limit, offset int) ([]*domain.Review, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.reviewStore.List(ctx, limit, offset)
}
