package transportGRPC

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"marketplace/catalog/internal/domain"
	pb "marketplace/proto/catalog"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCServer struct {
	pb.UnimplementedCatalogServiceServer
	svc GRPCService
	log *slog.Logger
}

func NewGRPCServer(svc GRPCService, log *slog.Logger) *GRPCServer {
	return &GRPCServer{svc: svc, log: log}
}

func (s *GRPCServer) GetProductPrice(ctx context.Context, req *pb.GetProductPriceRequest) (*pb.GetProductPriceResponse, error) {
	s.log.Info("gRPC: looking up for product price", "product_id", req.ProductId)

	id, err := uuid.Parse(req.ProductId)
	if err != nil {
		s.log.Warn("failed to parse product_id", "product_id", req.ProductId, "error", err)
		return nil, fmt.Errorf("invalid product_id format: %w", err)
	}

	price, err := s.svc.GetProductPriceByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return nil, status.Error(codes.NotFound, domain.ErrProductNotFound.Error())
		}

		s.log.Error("gRPC: failed to GetProductPrice", "product_id", req.ProductId, "error", err)
		return nil, status.Error(codes.Internal, "internal server error")
	}

	return &pb.GetProductPriceResponse{
		Exists: true,
		Price:  price,
	}, nil
}
