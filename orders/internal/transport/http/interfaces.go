package transportHTTP

import (
	"context"
	"marketplace/orders/internal/domain"

	"github.com/google/uuid"
)

type OrdersService interface {
	CreateOrder(ctx context.Context, userID uuid.UUID, items []domain.OrderItem) (uuid.UUID, error)
}
