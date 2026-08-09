package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"marketplace/pkg/kafka/events"

	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
)

type Consumer struct {
	productReader *kafka.Reader
	orderReader   *kafka.Reader
	log           *slog.Logger
}

func NewConsumer(brokers []string, log *slog.Logger) *Consumer {
	pr := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       "ProductCreated",
		GroupID:     "inventory-product-group-v4",
		StartOffset: kafka.FirstOffset,
	})

	or := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       "OrderCreated",
		GroupID:     "inventory-order-group-v4",
		StartOffset: kafka.FirstOffset,
	})

	return &Consumer{
		productReader: pr,
		orderReader:   or,
		log:           log,
	}
}

func (c *Consumer) StartProductConsumer(ctx context.Context, svc ProductService) {
	for {
		msg, err := c.productReader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			c.log.Error("kafka.StartProductConsumer failed to read message", "error", err)
			continue
		}

		var event events.ProductCreatedEvent

		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.log.Error("kafka.StartProductConsumer failed to unmarshal message", "msg", msg.Value, "error", err)
		}

		// Достаем trace-id
		carrier := kafkaCarrier(msg.Headers)
		traceCtx := otel.GetTextMapPropagator().Extract(ctx, &carrier)

		if err := svc.ProcessProductCreated(traceCtx, event); err != nil {
			c.log.Error("failed to process product created", "error", err)
			continue
		}
	}
}

func (c *Consumer) StartOrderConsumer(ctx context.Context, svc OrderService) {
	for {
		msg, err := c.orderReader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			c.log.Error("kafka.StartOrderConsumer failed to read message", "error", err)
			continue
		}

		var event events.OrderCreatedEvent

		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.log.Error("kafka.StartOrderConsumer failed to unmarshal message", "msg", msg.Value, "error", err)
			continue
		}

		// trace id
		carrier := kafkaCarrier(msg.Headers)
		traceCtx := otel.GetTextMapPropagator().Extract(ctx, &carrier)

		if err := svc.ProcessOrderCreated(traceCtx, event); err != nil {
			c.log.Error("failed to process order created", "error", err)
			continue
		}
	}
}

func (c *Consumer) Close() error {
	err1 := c.productReader.Close()
	err2 := c.orderReader.Close()
	if err1 != nil {
		return err1
	}
	return err2
}
