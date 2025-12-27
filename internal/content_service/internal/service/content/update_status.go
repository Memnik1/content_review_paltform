package content

import (
	"context"
	"fmt"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
)

func (s *ContentService) UpdateStatus(ctx context.Context, id string, status domain.ContentStatus) error {
	if id == "" {
		return fmt.Errorf("invalid content id")
	}
	if status != domain.StatusPending && status != domain.StatusApproved && status != domain.StatusRejected {
		return fmt.Errorf("invalid status")
	}
	return s.contentStore.UpdateStatus(ctx, id, status)
}
