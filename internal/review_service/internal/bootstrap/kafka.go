package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/review_service/config"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/kafka"
)

func InitKafkaConsumer(cfg *config.Config) *kafka.Consumer {
	return kafka.NewKafkaConsumer(
		cfg.KafkaBrokers,
		cfg.KafkaTopic,
		cfg.KafkaGroupID,
	)
}
