package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/service/content"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/storage/kafka"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/storage/postgres"
)

func InitContentService(
	repo *postgres.Postgres,
	publisher *kafka.Producer,
) *content.ContentService {
	return content.NewContentService(repo, publisher)
}
