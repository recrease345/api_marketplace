package service

import (
	"context"
	"marketplace/catalog/internal/domain"
	"marketplace/pkg/kafka/events"

	"github.com/google/uuid"
)

type CatalogRepo interface {
	CreateProduct(ctx context.Context, product domain.Product) error
	GetProductPriceByID(ctx context.Context, id uuid.UUID) (int64, error)
}

type Producer interface {
	PublishProductCreated(ctx context.Context, event events.ProductCreatedEvent) error
}
