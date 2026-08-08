package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"marketplace/pkg/kafka/events"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *kafka.Reader
	log    *slog.Logger
}

func NewConsumer(brokers []string, log *slog.Logger) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       "OrderStatusChanged",
		GroupID:     "order-status-group-v5",
		StartOffset: kafka.FirstOffset,
	})

	return &Consumer{
		reader: r,
		log:    log,
	}
}

func (c *Consumer) Start(ctx context.Context, svc StatusService) {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			c.log.Error("kafka.Start: failed to read message", "error", err)
			continue
		}

		var event events.OrderStatusChangedEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.log.Error("kafka.Start: failed to unmarshal msg", "error", err)
			continue
		}

		if err := svc.ProcessOrderStatusChanged(ctx, event); err != nil {
			continue
		}
	}
}

func (c *Consumer) Close() error {
	err1 := c.reader.Close()
	return err1
}
