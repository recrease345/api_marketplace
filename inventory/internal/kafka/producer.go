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

type Producer struct {
	writer *kafka.Writer
	log    *slog.Logger
}

func NewProducer(brokers []string, log *slog.Logger) *Producer {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    "OrderStatusChanged",
		Balancer: &kafka.LeastBytes{},
	}

	return &Producer{
		writer: w,
		log:    log,
	}
}

func (p *Producer) OrderStatusChanged(ctx context.Context, event events.OrderStatusChangedEvent) error {
	msgJSON, err := json.Marshal(event)
	if err != nil {
		p.log.Error("failed to marshal json", "event", event, "error", err)
		return fmt.Errorf("kafka.OrderStatusChanged failed to marshal json: %w", err)
	}

	kafkaMsg := kafka.Message{
		Key:   []byte(event.OrderID.String()),
		Value: msgJSON,
	}

	// trace id
	carrier := kafkaCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, &carrier)
	kafkaMsg.Headers = carrier

	if err := p.writer.WriteMessages(ctx, kafkaMsg); err != nil {
		p.log.Error("kafka.OrderStatusChanged failed to send message to kafka", "msg", msgJSON, "error", err)
		return fmt.Errorf("kafka: failed to send message: %w", err)
	}

	p.log.Info("kafka: message sent", "topic", p.writer.Topic, "order_id", event.OrderID, "status", event.Status)
	return nil
}

func (p *Producer) Close() error {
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
