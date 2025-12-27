package bootstrap

import (
	"fmt"
	"github.com/Memnik1/content_review_platform/internal/content_service/config"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/storage/postgres"
	"log"
)

func InitPGStorage(cfg *config.Config) *postgres.Postgres {
	storage, err := postgres.NewPostgres(cfg.PostgresDSN)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации БД, %v", err))
		panic(err)
	}
	return storage
}
