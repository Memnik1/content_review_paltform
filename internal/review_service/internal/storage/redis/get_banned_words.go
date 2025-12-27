package redis

import (
	"context"
	"errors"
	"fmt"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/proto"
)

func (r *RedisCacheRepository) GetBannedWords(ctx context.Context) ([]string, error) {
	val, err := r.client.Get(ctx, bannedWordsKey).Result()
	if errors.Is(err, redis.Nil) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get banned words: %w", err)
	}
	bannedWords := &v1.BannedWordsList{}
	if err = proto.Unmarshal([]byte(val), bannedWords); err != nil {
		return nil, fmt.Errorf("failed to unmarshal banned words: %w", err)
	}
	return bannedWords.Words, nil
}
