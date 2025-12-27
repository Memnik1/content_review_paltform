package main

import (
	"fmt"

	"github.com/Memnik1/content_review_platform/internal/review_service/config"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/bootstrap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	mongo := bootstrap.InitMongo(cfg)
	redis := bootstrap.InitRedis(cfg)
	reviewRepo := bootstrap.InitReviewRepository(mongo, cfg)
	cacheRepo := bootstrap.InitCacheRepository(redis)
	grpcClient := bootstrap.InitContentGrpcClient(cfg)
	contentClient := bootstrap.InitContentClient(grpcClient)
	reviewService := bootstrap.InitReviewService(reviewRepo, cacheRepo, contentClient)
	kafkaConsumer := bootstrap.InitKafkaConsumer(cfg)
	consumer := bootstrap.InitContentCreatedConsumer(kafkaConsumer, reviewService, contentClient)
	httpAPI := bootstrap.InitHTTPAPI(reviewService)
	bootstrap.AppRun(consumer, httpAPI, cfg)
}
