package review_service

import (
	"context"
)

func (s *ReviewService) RefreshBannedWords(ctx context.Context) error {
	defaultBannedWords := []string{
		"spam", "scam", "fake", "fraud", "illegal",
		"hack", "crack", "pirate", "stolen",
	}
	return s.cacheRepo.SetBannedWords(ctx, defaultBannedWords)
}
