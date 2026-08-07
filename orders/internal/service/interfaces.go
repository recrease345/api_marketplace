package service

import (
	"context"
	"marketplace/orders/internal/domain"
	"marketplace/pkg/kafka/events"

	"github.com/google/uuid"
)

type OrderRepo interface {
	CreateOrder(ctx context.Context, order domain.Order) error
	UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string) error
}

type CatalogClient interface {
	GetProductPrice(ctx context.Context, productID uuid.UUID) (int64, error)
}

type EventProducer interface {
	PublishOrderCreated(ctx context.Context, event events.OrderCreatedEvent) error
}
