package repository

import (
	"context"
	"errors"
	"fmt"
	"marketplace/catalog/internal/config"
	"marketplace/catalog/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func NewPostgresRepository(db *pgxpool.Pool, cfg *config.Config) *PostgresRepository {
	return &PostgresRepository{db: db, cfg: cfg}
}

// Создание продукта
func (r *PostgresRepository) CreateProduct(ctx context.Context, product domain.Product) error {
	query := `INSERT INTO products(id,name,description,price)
	VALUES($1, $2, $3, $4)`

	if _, err := r.db.Exec(ctx, query, product.ID, product.Name, product.Description, product.Price); err != nil {
		return fmt.Errorf("repository.CreateProduct: %w", err)
	}

	return nil
}

// цена товара по айди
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
