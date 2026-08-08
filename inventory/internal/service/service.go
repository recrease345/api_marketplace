package service

import (
	"context"
	"fmt"
	"log/slog"
	"marketplace/pkg/kafka/events"
)

type Service struct {
	repo     StockRepo
	producer EventProducer
	log      *slog.Logger
}

func NewService(repo StockRepo, producer EventProducer, log *slog.Logger) *Service {
	return &Service{
		repo:     repo,
		producer: producer,
		log:      log,
	}
}

func (s *Service) ProcessProductCreated(ctx context.Context, event events.ProductCreatedEvent) error {
	if event.Quantity <= 0 {
		return fmt.Errorf("invalid quantity")
	}

	if err := s.repo.CreateStock(ctx, event.ProductID, event.Quantity); err != nil {
		s.log.Error("failed to create stock", "event", event, "error", err)
		return fmt.Errorf("service.ProcessProductCreated: %w", err)
	}

	s.log.Info("stock record created!", "product_id", event.ProductID, "quantity", event.Quantity)
	return nil
}

func (s *Service) ProcessOrderCreated(ctx context.Context, event events.OrderCreatedEvent) error {
	for _, item := range event.Items {
		if item.Quantity <= 0 {
			return fmt.Errorf("product %s has invalid quantity", item.ProductID)
		}
	}

	status := "approved"

	if err := s.repo.ReserveItems(ctx, event.Items); err != nil {
		s.log.Warn("failed to reserve items, rejecting order", "error", err)
		status = "rejected"
	}

	statusEvent := events.OrderStatusChangedEvent{
		OrderID: event.OrderID,
		Status:  status,
	}

	if err := s.producer.OrderStatusChanged(ctx, statusEvent); err != nil {
		s.log.Error("!!! failed to publish order status !!!", "order_id", statusEvent.OrderID, "error", err)
		return fmt.Errorf("service.ProcessOrderCreated: %w", err)
	}

	s.log.Info("order processed and status published", "order_id", statusEvent.OrderID, "status", status)
	return nil
}
