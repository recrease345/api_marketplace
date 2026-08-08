package transportHTTP

import (
	"context"
	"marketplace/catalog/internal/domain"

	"github.com/google/uuid"
)

type CatalogService interface {
	CreateProduct(ctx context.Context, product domain.Product, quantity int) (uuid.UUID, error)
}
