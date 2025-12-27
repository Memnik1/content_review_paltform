package bootstrap

import (
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/content_service/config"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/api/grpc"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/api/grpc/content_server"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/service/content"
)

func InitGrpcServer(cfg *config.Config) *grpc.Grpc {
	return grpc.NewGrpcServer(cfg.GrpcPort)
}

func InitContentGrpcHandler(contentService *content.ContentService, grpcServer *grpc.Grpc) {
	contentGrpcServer := content_server.NewContentServer(contentService)
	v1.RegisterContentServiceServer(grpcServer.GetServer(), contentGrpcServer)
}
