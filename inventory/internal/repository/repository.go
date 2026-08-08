package repository

import (
	"context"
	"errors"
	"fmt"
	"marketplace/inventory/internal/domain"
	"marketplace/pkg/kafka/events"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateStock(ctx context.Context, productID uuid.UUID, quantity int) error {
	query := `
	INSERT INTO stocks(product_id, available_quantity) 
	VALUES($1, $2)
	`

	if _, err := r.db.Exec(ctx, query, productID, quantity); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("record of the product strocks already exists")
		}

		return fmt.Errorf("repository.CreateStocks: %w", err)
	}

	return nil
}

func (r *PostgresRepository) ReserveItems(ctx context.Context, items []events.OrderItemEvent) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin trasaction: %w", err)
	}

	defer tx.Rollback(ctx)

	for _, item := range items {
		query := `
		UPDATE stocks
		SET available_quantity = available_quantity - $1
		WHERE product_id = $2 AND available_quantity >= $1`

		tag, err := tx.Exec(ctx, query, item.Quantity, item.ProductID)
		if err != nil {
			return fmt.Errorf("failed to update stocks to product %s: %w", item.ProductID, err)
		}

		if tag.RowsAffected() == 0 {
			return domain.ErrInsufficientStock
		}
	}

	return tx.Commit(ctx)
}
