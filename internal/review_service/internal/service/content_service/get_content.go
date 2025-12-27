package content_service

import (
	"context"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
)

func (s *ContentService) GetContent(ctx context.Context, contentID string) (*domain.ContentData, error) {
	resp, err := s.client.GetContent(ctx, &v1.GetContentRequest{
		ContentId: contentID,
	})
	if err != nil {
		return nil, err
	}
	createdAt := resp.CreatedAt.AsTime()
	return &domain.ContentData{
		ID:        resp.Id,
		AuthorID:  resp.AuthorId,
		Title:     resp.Title,
		Body:      resp.Body,
		Status:    resp.Status.String(),
		CreatedAt: createdAt,
	}, nil
}
