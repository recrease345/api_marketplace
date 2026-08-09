package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"marketplace/pkg/kafka/events"

	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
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

	carrier := kafkaCarrier{}

	// trace
	otel.GetTextMapPropagator().Inject(ctx, &carrier)
	kafkaMsg.Headers = carrier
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

type kafkaCarrier []kafka.Header

func (c kafkaCarrier) Get(key string) string {
	for _, header := range c {
		if header.Key == key {
			return string(header.Value)
		}
	}

	return ""
}

func (c *kafkaCarrier) Set(key, value string) {
	*c = append(*c, kafka.Header{Key: key, Value: []byte(value)})
}

func (c kafkaCarrier) Keys() []string {
	keys := make([]string, 0, len(c))

	for _, header := range c {
		keys = append(keys, header.Key)
	}

	return keys
}
