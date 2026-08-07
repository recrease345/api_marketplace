package domain

import (
	"time"

	"github.com/google/uuid"
)

type OrderItem struct {
	ID       uuid.UUID
	Quantity int
	Price    int64
}

type Order struct {
	ID uuid.UUID
	UserID uuid.UUID
	Status string // pending, approved, rejected
	TotalPrice int64
	Items []OrderItem
	CreatedAt time.Time
}
