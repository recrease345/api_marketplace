package repository

import (
	"context"
	"errors"
	"fmt"
	"marketplace/auth/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// структура репозитория
type AuthRepository struct {
	db *pgxpool.Pool
}

// конструктор репозитория
func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

func (r *AuthRepository) CreateUser(ctx context.Context, user domain.User) (uuid.UUID, error) {
	query := `
	INSERT INTO users (username,email,password_hash)
	VALUES ($1,$2,$3)
	RETURNING id
	`

	var userID uuid.UUID

	err := r.db.QueryRow(ctx, query, user.Username, user.Email, user.PasswordHash).Scan(&userID)
	if err != nil {
		// проверка на нарушение уникальное ограничения(23505)
		var postgresErr *pgconn.PgError
		if errors.As(err, &postgresErr) && postgresErr.Code == "23505" {
			return uuid.Nil, domain.ErrUserExists
		}
		return uuid.Nil, fmt.Errorf("repository.CreateUser: %w", err)
	}

	return userID, nil
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	query := `
	SELECT id, username, email, password_hash, created_at, updated_at
	FROM users WHERE email = $1`

	var user domain.User

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		// Если строка не найдена
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}

		return domain.User{}, fmt.Errorf("repository.GetUserByEmail: %w", err)
	}

	return user, nil
}

func (r *AuthRepository) GetUserByID(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	query := `
	SELECT  id, username, email, password_hash, created_at, updated_at
	FROM users WHERE id = $1`

	var user domain.User

	err := r.db.QueryRow(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		// Если пользователь не найден
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}

		return domain.User{}, fmt.Errorf("repository.GetUserByID: %w", err)
	}

	return user, nil
}

// юзернеймы по айди для чата

func (r *AuthRepository) GetUsernamesByID(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	if len(userIDs) == 0 {
		return make(map[uuid.UUID]string), nil
	}

	query := `
	SELECT id, username FROM users WHERE id = ANY($1)`

	rows, err := r.db.Query(ctx, query, userIDs)
	if err != nil {
		return nil, fmt.Errorf("repository.GetUsernamesByID: %w", err)
	}

	defer rows.Close()

	usernames := make(map[uuid.UUID]string)

	for rows.Next() {
		var id uuid.UUID
		var username string

		if err := rows.Scan(&id, &username); err != nil {
			return nil, fmt.Errorf("repository.GetUsernamesByID rows scan: %w", err)
		}

		usernames[id] = username
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.GetUsernamesByID rows: %w", err)
	}

	return usernames, nil
}

// Создание refresh session

func (r *AuthRepository) CreateRefreshSession(ctx context.Context, session domain.RefreshSession) error {
	query := `
	INSERT INTO refresh_tokens (token_hash, user_id, family_id, fingerprint, expires_at, is_revoked)
	VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(ctx, query,
		session.TokenHash,
		session.UserID,
		session.FamilyID,
		session.Fingerprint,
		session.ExpiresAt,
		session.IsRevoked,
	)
	if err != nil {
		return fmt.Errorf("repository.CreateRefreshSession: %w", err)
	}

	return nil
}

// Получение сессии по хэшу токена
func (r *AuthRepository) GetRefreshSession(ctx context.Context, tokenHash string) (domain.RefreshSession, error) {
	query := `
	SELECT token_hash, user_id, family_id, fingerprint, expires_at, is_revoked,	created_at
	FROM refresh_tokens WHERE token_hash = $1
	`

	var session domain.RefreshSession

	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&session.TokenHash,
		&session.UserID,
		&session.FamilyID,
		&session.Fingerprint,
		&session.ExpiresAt,
		&session.IsRevoked,
		&session.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.RefreshSession{}, domain.ErrRefreshTokenNotFound
		}

		return domain.RefreshSession{}, fmt.Errorf("repository.GetRefreshSession: %w", err)
	}

	return session, nil
}

// Отозвать токен
func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	query := `
	UPDATE refresh_tokens SET is_revoked = true
	WHERE token_hash = $1 AND is_revoked = false`

	commandTag, err := r.db.Exec(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("repository.RevokeRefreshToken: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return domain.ErrRefreshTokenNotFound
	}

	return nil
}

// Отозвать все токены семьи(при попытке
// повторного использования отозванного токена)

func (r *AuthRepository) RevokeAllFamilyTokens(ctx context.Context, familyID uuid.UUID) error {
	query := `
	UPDATE refresh_tokens SET is_revoked = true
	WHERE family_id = $1 AND is_revoked = false`

	_, err := r.db.Exec(ctx, query, familyID)
	if err != nil {
		return fmt.Errorf("repository.RevokeAllFamilyTokens: %w", err)
	}

	return nil
}

// Отзывает все токены  юзера(логаут)

func (r *AuthRepository) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	query := `
	UPDATE refresh_tokens SET is_revoked = true
	WHERE user_id = $1 AND is_revoked = false`

	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("repository.RevokeAllUserTokens: %w", err)
	}

	return nil
}

// GetUsernamesByIDs достает имена сразу для нескольких юзеров (оптимизация N+1)
func (r *AuthRepository) GetUsernamesByIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	if len(userIDs) == 0 {
		return make(map[uuid.UUID]string), nil
	}

	query := `SELECT id, username FROM users WHERE id = ANY($1)`

	rows, err := r.db.Query(ctx, query, userIDs)
	if err != nil {
		return nil, fmt.Errorf("repository.GetUsernamesByIDs: %w", err)
	}
	defer rows.Close()

	usernames := make(map[uuid.UUID]string)

	for rows.Next() {
		var id uuid.UUID
		var username string

		if err := rows.Scan(&id, &username); err != nil {
			return nil, fmt.Errorf("repository.GetUsernamesByIDs rows scan: %w", err)
		}

		usernames[id] = username
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.GetUsernamesByIDs rows: %w", err)
	}

	return usernames, nil
}
