package kafka

import (
	"context"
	v1 "github.com/Memnik1/content_review_platform/api/gen/content_service/v1"
	"github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/proto"
)

type Producer struct {
	writer *kafka.Writer
	topic  string
}

func NewKafkaProducer(brokers []string, topic string) *Producer {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &Producer{
		writer: writer,
		topic:  topic,
	}
}

func (p *Producer) PublishContentCreated(
	ctx context.Context,
	event *v1.ContentCreated,
) error {
	data, err := proto.Marshal(event)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Key:   []byte(event.ContentID),
		Value: data,
	}
	return p.writer.WriteMessages(ctx, msg)
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
