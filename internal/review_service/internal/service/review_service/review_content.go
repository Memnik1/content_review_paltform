package review_service

import (
	"context"
	"fmt"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
	"strings"
	"time"
)

func (s *ReviewService) ReviewContent(ctx context.Context, content *domain.ContentData) (*domain.Review, error) {
	violations := s.analyzeContent(ctx, content)
	status := domain.ReviewApproved
	if len(violations) > 0 {
		status = domain.ReviewRejected
	}
	review := &domain.Review{
		ID:         content.ID,
		ContentID:  content.ID,
		Status:     status,
		Violations: violations,
		ReviewedAt: time.Now(),
	}
	if err := s.reviewStore.Create(ctx, review); err != nil {
		return nil, fmt.Errorf("failed to save review: %w", err)
	}
	contentStatus := "APPROVED"
	if status == domain.ReviewRejected {
		contentStatus = "REJECTED"
	}
	if err := s.contentClient.UpdateStatus(ctx, content.ID, contentStatus); err != nil {
		return nil, fmt.Errorf("failed to update content status: %w", err)
	}
	return review, nil
}

func (s *ReviewService) analyzeContent(ctx context.Context, content *domain.ContentData) []domain.Violation {
	var violations []domain.Violation
	if len(content.Title) < 5 {
		violations = append(violations, domain.Violation{
			Rule:        "title_too_short",
			Description: "Title must be at least 5 characters",
			Severity:    "high",
		})
	}
	if len(content.Body) < 10 {
		violations = append(violations, domain.Violation{
			Rule:        "body_too_short",
			Description: "Body must be at least 10 characters",
			Severity:    "high",
		})
	}
	if len(content.Body) > 10000 {
		violations = append(violations, domain.Violation{
			Rule:        "body_too_long",
			Description: "Body must not exceed 10000 characters",
			Severity:    "medium",
		})
	}
	bannedWords, err := s.cacheRepo.GetBannedWords(ctx)
	if err == nil && len(bannedWords) > 0 {
		fullText := strings.ToLower(content.Title + " " + content.Body)
		for _, word := range bannedWords {
			if strings.Contains(fullText, strings.ToLower(word)) {
				violations = append(violations, domain.Violation{
					Rule:        "banned_word",
					Description: fmt.Sprintf("Contains banned word: %s", word),
					Severity:    "critical",
				})
			}
		}
	}
	return violations
}
