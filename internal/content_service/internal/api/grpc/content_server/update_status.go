package content_server

import (
	"context"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *ContentServer) UpdateStatus(
	ctx context.Context,
	req *v1.UpdateStatusRequest,
) (*emptypb.Empty, error) {
	status := mapProtoToStatus(req.Status)
	err := s.contentService.UpdateStatus(ctx, req.ContentId, status)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func mapProtoToStatus(status v1.StatusEnum) domain.ContentStatus {
	switch status {
	case v1.StatusEnum_APPROVE:
		return domain.StatusApproved
	case v1.StatusEnum_REJECT:
		return domain.StatusRejected
	default:
		return domain.StatusApproved
	}
}
