package kafka

import (
	"context"
	"marketplace/pkg/kafka/events"
)

type StatusService interface {
	ProcessOrderStatusChanged(ctx context.Context, event events.OrderStatusChangedEvent) error
}
