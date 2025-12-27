package redis

import (
	"context"
)

func (r *RedisCacheRepository) IsCached(ctx context.Context) bool {
	_, err := r.client.Get(ctx, bannedWordsKey).Result()
	return err == nil
}
