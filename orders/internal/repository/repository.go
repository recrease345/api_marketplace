package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"marketplace/orders/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateOrder(ctx context.Context, order domain.Order) error {
	itemsJSON, err := json.Marshal(order.Items)
	if err != nil {
		return fmt.Errorf("repository.CreateOrder invalid order items: %w", err)
	}

	query := `
	INSERT INTO orders(id, user_id, status, total_price, items)
	VALUES($1,$2,$3,$4,$5)`

	if _, err := r.db.Exec(ctx, query, order.ID, order.UserID, order.Status, order.TotalPrice, itemsJSON); err != nil {
		return fmt.Errorf("repository.CreateOrder: %w", err)
	}

	return nil
}

func (r *PostgresRepository) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, status string) error {
	query := `
	UPDATE orders SET status = $1 WHERE id = $2`

	if _, err := r.db.Exec(ctx, query, orderID, status); err != nil {
		return fmt.Errorf("repository.UpdateOrder: %w", err)
	}

	return nil
}
