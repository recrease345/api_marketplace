package service

import (
	"context"
	"marketplace/pkg/kafka/events"

	"github.com/google/uuid"
)

type StockRepo interface {
	ReserveItems(ctx context.Context, items []events.OrderItemEvent) error
	CreateStock(ctx context.Context, productID uuid.UUID, quantity int) error
}

type EventProducer interface {
	OrderStatusChanged(ctx context.Context, event events.OrderStatusChangedEvent) error
}
