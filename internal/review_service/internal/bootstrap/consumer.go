package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/consumer/content_created_event_consumer"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/service/content_service"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/service/review_service"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/kafka"
)

func InitContentCreatedConsumer(
	kafkaConsumer *kafka.Consumer,
	reviewService *review_service.ReviewService,
	contentClient *content_service.ContentService,
) *content_created_event_consumer.ContentCreatedEventConsumer {
	return content_created_event_consumer.NewContentCreatedEventConsumer(
		reviewService,
		contentClient,
		kafkaConsumer,
	)
}

