package transportGRPC

import (
	"context"

	"github.com/google/uuid"
)

type GRPCService interface {
	GetProductPriceByID(ctx context.Context, id uuid.UUID) (int64, error)
}
