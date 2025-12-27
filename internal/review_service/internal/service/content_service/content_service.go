package content_service

import (
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
)

type ContentService struct {
	client v1.ContentServiceClient
}

func NewContentService(client v1.ContentServiceClient) *ContentService {
	return &ContentService{client: client}
}
