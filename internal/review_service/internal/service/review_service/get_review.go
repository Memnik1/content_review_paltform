package review_service

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
)

func (s *ReviewService) GetReview(ctx context.Context, contentID string) (*domain.Review, error) {
	return s.reviewStore.GetByContentID(ctx, contentID)
}
