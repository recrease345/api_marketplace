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
		Addr:     kafka.TCP(brokers...), // адреса брокеров
		Topic:    "OrderCreated",
		Balancer: &kafka.LeastBytes{}, // балансироващик партиций
	}

	return &KafkaProducer{
		writer: w,
		log:    log,
	}
}

func (p *KafkaProducer) PublishOrderCreated(ctx context.Context, event events.OrderCreatedEvent) error {
	// сериализуем в json
	jsonMsg, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// сообщение
	kafkaMsg := kafka.Message{
		Key:   []byte(event.OrderID.String()),
		Value: jsonMsg,
	}

	// отправка
	if err := p.writer.WriteMessages(ctx, kafkaMsg); err != nil {
		p.log.Error("failed to write message to kafka", "error", err)
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}

	p.log.Info("Message sent to kafka!", "topic", p.writer.Topic, "order_id", event.OrderID)
	return nil
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}
