package service

import (
	"context"
	"fmt"
	"log/slog"
	"marketplace/orders/internal/domain"
	"marketplace/pkg/kafka/events"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo     OrderRepo
	catalog  CatalogClient
	producer EventProducer
	log      *slog.Logger
}

func NewService(repo OrderRepo, catalog CatalogClient, producer EventProducer, log *slog.Logger) *Service {
	return &Service{
		repo:     repo,
		catalog:  catalog,
		producer: producer,
		log:      log,
	}
}

func (s *Service) CreateOrder(ctx context.Context, userID uuid.UUID, items []domain.OrderItem) (uuid.UUID, error) {
	if len(items) == 0 {
		return uuid.Nil, domain.ErrEmptyOrder
	}

	var totalPrice int64
	eventItems := make([]events.OrderItemEvent, 0, len(items))

	for i, item := range items {
		if item.Quantity <= 0 {
			return uuid.Nil, fmt.Errorf("service.Createorder: %w: product %s", domain.ErrInvalidQuantity, item.ID)
		}

		price, err := s.catalog.GetProductPrice(ctx, item.ID)
		if err != nil {
			s.log.Warn("product not found in catalog", "product_id", item.ID, "error", err)
			return uuid.Nil, fmt.Errorf("%w: %s", domain.ErrProductNotFound, item.ID)
		}

		items[i].Price = price
		totalPrice += price * int64(item.Quantity)

		eventItems = append(eventItems, events.OrderItemEvent{
			ProductID: item.ID,
			Quantity:  item.Quantity,
		})
	}

	orderID := uuid.New()
	order := domain.Order{
		ID:         orderID,
		UserID:     userID,
		Status:     "pending",
		TotalPrice: totalPrice,
		Items:      items,
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.repo.CreateOrder(ctx, order); err != nil {
		s.log.Error("failed to save order", "order", order, "error", err)
		return uuid.Nil, fmt.Errorf("failed to save order: %w", err)
	}

	event := events.OrderCreatedEvent{
		OrderID: orderID,
		Items:   eventItems,
	}

	if err := s.producer.PublishOrderCreated(ctx, event); err != nil {
		// компенсирующая транзакция
		s.log.Error("failed to publish OrderCreated event, compensating..", "order_id", orderID, "error", err)

		updErr := s.repo.UpdateOrderStatus(ctx, orderID, "rejected")
		if updErr != nil {
			// если бд упала логируем и чиним вручную :(
			s.log.Error("!!! FAILED TO ROLLBACK order status", "order_id", orderID, "error", updErr)
		}

		return uuid.Nil, fmt.Errorf("failed to proccess order, please try again later")
	}

	s.log.Info("order successfully created and published", "order_id", orderID)

	return orderID, nil
}

func (s *Service) ProcessOrderStatusChanged(ctx context.Context, event events.OrderStatusChangedEvent) error {
	if err := s.repo.UpdateOrderStatus(ctx, event.OrderID, event.Status); err != nil {
		s.log.Error("service.ProcessOrderStatusChanged", "order_id", event.OrderID, "error", err)
		return err
	}

	s.log.Info("order status updated successfully", "order_id", event.OrderID, "status", event.Status)
	return nil
}
