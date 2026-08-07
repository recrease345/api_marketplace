package transportHTTP

import (
	"context"
	"marketplace/catalog/internal/domain"

	"github.com/google/uuid"
)

type CatalogService interface {
	CreateProduct(ctx context.Context, product domain.Product) (uuid.UUID, error)
}
