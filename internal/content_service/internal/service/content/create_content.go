package content

import (
	"context"
	"fmt"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
	"time"
)

func (s *ContentService) CreateContent(ctx context.Context, authorID, title, body string) (*domain.Content, error) {
	if authorID == "" {
		return nil, fmt.Errorf("invalid author_id")
	}
	if len(title) == 0 || len(title) > 200 {
		return nil, fmt.Errorf("title must be between 1 and 200 characters")
	}
	if len(body) < 10 {
		return nil, fmt.Errorf("body must be at least 10 characters")
	}
	content := &domain.Content{
		ID:        uuid.NewString(),
		AuthorID:  authorID,
		Title:     title,
		Body:      body,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.contentStore.Create(ctx, content)
	if err != nil {
		return nil, fmt.Errorf("failed to create content: %w", err)
	}
	event := &v1.ContentCreated{
		ContentID: content.ID,
		AuthorID:  content.AuthorID,
		Title:     content.Title,
		Body:      content.Body,
		CreatedAt: timestamppb.New(content.CreatedAt),
	}
	if err = s.publisher.PublishContentCreated(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to publish event: %w", err)
	}
	return content, nil
}
