package events

import "github.com/google/uuid"

type OrderItemEvent struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

type OrderCreatedEvent struct {
	OrderID uuid.UUID        `json:"order_id"`
	Items   []OrderItemEvent `json:"items"`
}

type ProductCreatedEvent struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

type OrderStatusChangedEvent struct {
	OrderID uuid.UUID `json:"order_id"`
	Status  string    `json:"status"`
}
