package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/content_service/config"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/storage/kafka"
)

func InitKafkaProducer(cfg *config.Config) *kafka.Producer {
	return kafka.NewKafkaProducer(cfg.KafkaBrokers, cfg.KafkaTopic)
}
