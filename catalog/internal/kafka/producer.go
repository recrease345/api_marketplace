package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"marketplace/pkg/kafka/events"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	writer *kafka.Writer
	log    *slog.Logger
}

func NewKafkaProducer(brokers []string, log *slog.Logger) *KafkaProducer {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    "ProductCreated",
		Balancer: &kafka.LeastBytes{},
	}

	return &KafkaProducer{
		writer: w,
		log:    log,
	}
}

func (p *KafkaProducer) PublishProductCreated(ctx context.Context, event events.ProductCreatedEvent) error {
	msgJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("kafka: failed to marshal event: %w", err)
	}

	if err := p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.ProductID.String()),
		Value: msgJSON,
	}); err != nil {
		return fmt.Errorf("kafka: failed to send message: %w", err)
	}

	p.log.Info("kafka: message sent", "topic", p.writer.Topic, "product_id", event.ProductID)
	return nil
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}
