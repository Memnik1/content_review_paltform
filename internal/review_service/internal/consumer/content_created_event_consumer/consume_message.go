package content_created_event_consumer

import (
	"context"
	"fmt"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
	"google.golang.org/protobuf/proto"
)

func (s *ContentCreatedEventConsumer) ConsumeMessage(ctx context.Context) error {
	return s.messageConsumer.Consume(ctx, func(m domain.Message) error {
		event := &v1.ContentCreated{}
		if err := proto.Unmarshal(m.Value, event); err != nil {
			return err
		}
		content, err := s.contentClient.GetContent(ctx, event.ContentID)
		if err != nil {
			return fmt.Errorf("failed to get content: %w", err)
		}
		_, err = s.reviewService.ReviewContent(ctx, content)
		if err != nil {
			return fmt.Errorf("failed to review content: %w", err)
		}
		return nil
	})
}
