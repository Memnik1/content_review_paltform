package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/review_service/config"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/storage/mongo"
	mongoDriver "go.mongodb.org/mongo-driver/mongo"
)

func InitReviewRepository(client *mongoDriver.Client, cfg *config.Config) *mongo.MongoReviewStorage {
	db := client.Database(cfg.MongoDB)
	return mongo.NewMongoReviewRepository(db)
}
