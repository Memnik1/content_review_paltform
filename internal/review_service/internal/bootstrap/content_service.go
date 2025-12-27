package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/service/content_service"
)

func InitContentClient(grpcClient *ContentServiceGrpcClient) *content_service.ContentService {
	return content_service.NewContentService(grpcClient.Client)
}
