package transportGRPC

import (
	"context"
	"fmt"
	"log/slog"
	"marketplace/orders/internal/service"
	pb "marketplace/proto/catalog"

	"github.com/google/uuid"
	"google.golang.org/grpc"
)

// проверка интерфейса
var _ service.CatalogClient = (*CatalogGRPCClient)(nil)

type CatalogGRPCClient struct {
	client pb.CatalogServiceClient
	log    *slog.Logger
}

func NewCatalogGRPCClient(conn *grpc.ClientConn, log *slog.Logger) *CatalogGRPCClient {
	return &CatalogGRPCClient{
		client: pb.NewCatalogServiceClient(conn),
		log:    log,
	}
}

func (c *CatalogGRPCClient) GetProductPrice(ctx context.Context, productID uuid.UUID) (int64, error) {
	resp, err := c.client.GetProductPrice(ctx, &pb.GetProductPriceRequest{
		ProductId: productID.String(),
	})
	if err != nil {
		c.log.Error("gRPC: failed to get product price", "product_id", productID, "error", err)
		return 0, fmt.Errorf("gRPC: failed to get product price: %w", err)
	}

	return resp.Price, nil
}
