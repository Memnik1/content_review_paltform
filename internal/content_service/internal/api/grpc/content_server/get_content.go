package content_server

import (
	"context"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *ContentServer) GetContent(
	ctx context.Context,
	req *v1.GetContentRequest,
) (*v1.ContentResponse, error) {
	content, err := s.contentService.GetContent(ctx, req.ContentId)
	if err != nil {
		return nil, err
	}

	return &v1.ContentResponse{
		Id:        content.ID,
		AuthorId:  content.AuthorID,
		Title:     content.Title,
		Body:      content.Body,
		Status:    mapStatusToProto(content.Status),
		CreatedAt: timestamppb.New(content.CreatedAt),
	}, nil
}

func mapStatusToProto(status domain.ContentStatus) v1.StatusEnum {
	switch status {
	case domain.StatusApproved:
		return v1.StatusEnum_APPROVE
	case domain.StatusRejected:
		return v1.StatusEnum_REJECT
	default:
		return v1.StatusEnum_APPROVE
	}
}
