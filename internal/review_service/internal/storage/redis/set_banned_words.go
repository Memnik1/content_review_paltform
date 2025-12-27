package redis

import (
	"context"
	"fmt"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"google.golang.org/protobuf/proto"
)

func (r *RedisCacheRepository) SetBannedWords(ctx context.Context, words []string) error {
	bannedWords := &v1.BannedWordsList{
		Words: words,
	}
	data, err := proto.Marshal(bannedWords)
	if err != nil {
		return fmt.Errorf("failed to marshal banned words: %w", err)
	}
	err = r.client.Set(ctx, bannedWordsKey, data, 0).Err()
	if err != nil {
		return fmt.Errorf("failed to set banned words: %w", err)
	}
	return nil
}
