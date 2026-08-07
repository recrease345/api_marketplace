package service

import (
	"context"
	"marketplace/catalog/internal/domain"

	"github.com/google/uuid"
)

type CatalogRepo interface {
	CreateProduct(ctx context.Context, product domain.Product) error
	GetProductPriceByID(ctx context.Context, id uuid.UUID) (int64, error)
}