package kafka

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *kafka.Reader
}

func NewKafkaConsumer(
	brokers []string,
	topic string,
	groupID string,
) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})
	return &Consumer{
		reader: reader,
	}
}

func (c *Consumer) Consume(ctx context.Context, handler func(domain.Message) error) error {
	for {
		select {
		case <-ctx.Done():
			return c.reader.Close()
		default:
			m, err := c.reader.ReadMessage(ctx)
			if err != nil {
				return err
			}
			err = handler(domain.Message{Key: string(m.Key), Value: m.Value})
			if err != nil {
				return err
			}
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
