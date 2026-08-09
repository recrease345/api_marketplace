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

	tracer := otel.Tracer("kafka-producer")
	ctx, span := tracer.Start(ctx, "publish.ProductCreated")
	defer span.End()

	kafkaMsg := kafka.Message{
		Key:   []byte(event.ProductID.String()),
		Value: msgJSON,
	}

	// trace id
	carrier := kafkaCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, &carrier)
	kafkaMsg.Headers = carrier

	if err := p.writer.WriteMessages(ctx, kafkaMsg); err != nil {
		return fmt.Errorf("kafka: failed to send message: %w", err)
	}

	p.log.Info("kafka: message sent", "topic", p.writer.Topic, "product_id", event.ProductID)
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
