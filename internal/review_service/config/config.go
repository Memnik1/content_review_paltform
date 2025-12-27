package config

import (
	"fmt"
	"os"
)

type Config struct {
	ServerPort             string
	MongoURI               string
	MongoDB                string
	RedisAddr              string
	RedisPassword          string
	KafkaBrokers           []string
	KafkaTopic             string
	KafkaGroupID           string
	ContentServiceGrpcHost string
	ContentServiceGrpcPort string
}

func Load() (*Config, error) {
	cfg := &Config{
		ServerPort:             getEnv("SERVER_PORT", "8083"),
		MongoURI:               getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:                getEnv("MONGO_DB", "review_db"),
		RedisAddr:              getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:          getEnv("REDIS_PASSWORD", ""),
		KafkaBrokers:           []string{getEnv("KAFKA_BROKER", "localhost:9092")},
		KafkaTopic:             getEnv("KAFKA_TOPIC", "content_created"),
		KafkaGroupID:           getEnv("KAFKA_GROUP_ID", "github.com/Memnik1/content_review_platform/internal/review_service"),
		ContentServiceGrpcHost: getEnv("CONTENT_SERVICE_GRPC_HOST", "localhost"),
		ContentServiceGrpcPort: getEnv("CONTENT_SERVICE_GRPC_PORT", "9090"),
	}
	if cfg.MongoURI == "" {
		return nil, fmt.Errorf("MONGO_URI is required")
	}
	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
