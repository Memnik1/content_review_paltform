package content_service

import (
	"context"
	"fmt"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"strings"
)

func (s *ContentService) UpdateStatus(ctx context.Context, contentID string, status string) error {
	var statusEnum v1.StatusEnum
	switch strings.ToUpper(status) {
	case "APPROVED":
		statusEnum = v1.StatusEnum_APPROVE
	case "REJECTED":
		statusEnum = v1.StatusEnum_REJECT
	default:
		return fmt.Errorf("unknown content status: %s", status)
	}
	_, err := s.client.UpdateStatus(ctx, &v1.UpdateStatusRequest{
		ContentId: contentID,
		Status:    statusEnum,
	})
	return err
}
