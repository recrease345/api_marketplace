package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"marketplace/catalog/internal/domain"
	"marketplace/pkg/kafka/events"

	"github.com/google/uuid"
)

type Service struct {
	repo     CatalogRepo
	producer Producer
	log      *slog.Logger
}

func NewService(repo CatalogRepo, producer Producer, log *slog.Logger) *Service {
	return &Service{
		repo:     repo,
		producer: producer,
		log:      log,
	}
}

func (s *Service) CreateProduct(ctx context.Context, product domain.Product, quantity int) (uuid.UUID, error) {
	if product.Name == "" || product.Price <= 0 {
		return uuid.Nil, fmt.Errorf("service.CreateProduct: invalid product parameters")
	}

	if quantity < 0 {
		quantity = 0
	}

	product.ID = uuid.New()

	if err := s.repo.CreateProduct(ctx, product); err != nil {
		return uuid.Nil, fmt.Errorf("service.CreateProduct: %w", err)
	}

	event := events.ProductCreatedEvent{
		ProductID: product.ID,
		Quantity:  quantity,
	}

	if err := s.producer.PublishProductCreated(ctx, event); err != nil {
		// потом тут будет компенсирующая транзакция
		s.log.Error("failed to pubslish ProductCreated event", "event", event, "error", err)
		return uuid.Nil, fmt.Errorf("failed to proccess product creation")
	}

	return product.ID, nil
}

func (s *Service) GetProductPriceByID(ctx context.Context, id uuid.UUID) (int64, error) {
	price, err := s.repo.GetProductPriceByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			return 0, domain.ErrProductNotFound
		}

		return 0, fmt.Errorf("service.GetProductPriceByID: %w", err)
	}

	return price, nil
}
