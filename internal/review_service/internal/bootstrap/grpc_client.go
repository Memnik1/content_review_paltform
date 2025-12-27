package bootstrap

import (
	"fmt"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/review_service/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
)

type ContentServiceGrpcClient struct {
	Client v1.ContentServiceClient
}

func InitContentGrpcClient(cfg *config.Config) *ContentServiceGrpcClient {
	addr := fmt.Sprintf("%s:%s", cfg.ContentServiceGrpcHost, cfg.ContentServiceGrpcPort)
	log.Printf("Connecting to Content Service gRPC at %s...", addr)
	
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(fmt.Sprintf("failed to connect to content service gRPC: %v", err))
	}
	
	log.Printf("Successfully connected to Content Service gRPC at %s", addr)
	return &ContentServiceGrpcClient{
		Client: v1.NewContentServiceClient(conn),
	}
}
