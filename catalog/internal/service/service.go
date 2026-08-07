package service

import (
	"context"
	"errors"
	"fmt"
	"marketplace/catalog/internal/domain"

	"github.com/google/uuid"
)

type Service struct {
	repo CatalogRepo
}

func NewService(repo CatalogRepo) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateProduct(ctx context.Context, product domain.Product) (uuid.UUID, error) {
	if product.Name == "" || product.Price <= 0 {
		return uuid.Nil, fmt.Errorf("service.CreateProduct: invalid product parameters")
	}

	product.ID = uuid.New()

	if err := s.repo.CreateProduct(ctx, product); err != nil {
		return uuid.Nil, fmt.Errorf("service.CreateProduct: %w", err)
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
