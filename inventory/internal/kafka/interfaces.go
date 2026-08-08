package kafka

import (
	"context"
	"marketplace/pkg/kafka/events"
)

type ProductService interface {
	ProcessProductCreated(ctx context.Context, event events.ProductCreatedEvent) error
}

type OrderService interface {
	ProcessOrderCreated(ctx context.Context, event events.OrderCreatedEvent) error
}
