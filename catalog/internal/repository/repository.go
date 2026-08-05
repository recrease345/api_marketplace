package repository

import (
	"context"
	"errors"
	"marketplace/catalog/internal/config"
	"marketplace/catalog/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db  *pgxpool.Pool
	cfg config.Config
}

func (r *PostgresRepository) GetProductPriceByID(ctx context.Context, id uuid.UUID) (int64, error) {
	query := `
	SELECT price FROM products
	WHERE id = $1`

	var price int64

	err := r.db.QueryRow(ctx, query, id).Scan(&price)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrProductNotFound
		}

		return 0, err
	}

	return price, nil
}
