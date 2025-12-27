package content

import (
	"context"
	"fmt"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
)

func (s *ContentService) GetContent(ctx context.Context, id string) (*domain.Content, error) {
	if id == "" {
		return nil, fmt.Errorf("invalid content id")
	}
	content, err := s.contentStore.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return content, nil
}
