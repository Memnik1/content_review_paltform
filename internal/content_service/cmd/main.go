package main

import (
	"fmt"

	"github.com/Memnik1/content_review_platform/internal/content_service/config"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/bootstrap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	pgstorage := bootstrap.InitPGStorage(cfg)
	producer := bootstrap.InitKafkaProducer(cfg)
	contentService := bootstrap.InitContentService(pgstorage, producer)
	httpAPI := bootstrap.InitHTTPAPI(contentService)
	grpcServer := bootstrap.InitGrpcServer(cfg)
	bootstrap.InitContentGrpcHandler(contentService, grpcServer)
	bootstrap.AppRun(httpAPI, grpcServer, cfg)
}
