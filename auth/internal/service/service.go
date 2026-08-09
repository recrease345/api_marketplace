package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"marketplace/auth/internal/config"
	"marketplace/auth/internal/domain"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo       AuthUserRepo
	tokenRepo      AuthTokenRepo
	tokenManager   TokenManager
	refreshManager RefreshManager
	cfg            *config.Config
	log            *slog.Logger
}

func NewAuthService(
	userRepo AuthUserRepo,
	tokenRepo AuthTokenRepo,
	tokenManager TokenManager,
	refreshManager RefreshManager,
	cfg *config.Config,
	log *slog.Logger,
) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		tokenRepo:      tokenRepo,
		tokenManager:   tokenManager,
		refreshManager: refreshManager,
		cfg:            cfg,
		log:            log,
	}
}

// Хэш для защиты от тайминг аттак(в логине)
const fakeBcryptHash = "$2a$10$CwTycUXWue0Thq9StjUM0uJ8.0Q5c3X9Xs3X9Xs3X9Xs3X9Xs3X9Xs"

// Возвращает время жизни токена из конфига(для хэндлера)
func (s *AuthService) GetRefreshTokenTTL() time.Duration {
	return s.cfg.JWT.RefreshTokenTTL
}

// Регистрация
func (s *AuthService) Register(ctx context.Context, username, email, password string) (uuid.UUID, error) {
	// Хэширование пароля
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return uuid.Nil,
			fmt.Errorf("service.register failed to hash password: %w", err)
	}

	user := domain.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(passwordHash),
	}

	// Создание пользователя
	userID, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		if errors.Is(err, domain.ErrUserExists) {
			return uuid.Nil, domain.ErrUserExists
		}

		return uuid.Nil, fmt.Errorf("service.register failed to create user: %w", err)
	}

	return userID, nil
}

func (s *AuthService) Login(ctx context.Context, email, password, fingerprint string) (string, string, error) {
	// Поиск пользователя по почте
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			// защита от тайминг аттак
			_ = bcrypt.CompareHashAndPassword([]byte(fakeBcryptHash), []byte(password))
			return "", "", domain.ErrInvalidCredentials // Для безопасности возвращаем эту ошибку
		}

		return "", "", fmt.Errorf("service.login failed to find user by email: %w", err)
	}

	// Проверка хэшей паролей на соотвествие
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", "", domain.ErrInvalidCredentials
	}

	// Генерация access токена
	accessToken, err := s.tokenManager.GenerateNewAccessToken(user.ID, s.cfg.JWT.AccessTokenTTL)
	if err != nil {
		return "", "", fmt.Errorf("service.login failed to generate access token: %w", err)
	}

	// генерация рефреш токена
	refreshToken, err := s.refreshManager.NewRefreshToken()
	if err != nil {
		return "", "", fmt.Errorf("service.login failed to generate refresh token: %w", err)
	}

	// Создание сессии рефреш токена
	session := domain.RefreshSession{
		TokenHash:   s.refreshManager.Hash(refreshToken),
		UserID:      user.ID,
		FamilyID:    uuid.New(),
		Fingerprint: fingerprint,
		ExpiresAt:   time.Now().Add(s.cfg.JWT.RefreshTokenTTL),
		IsRevoked:   false,
		CreatedAt:   time.Now(),
	}

	if err := s.tokenRepo.CreateRefreshSession(ctx, session); err != nil {
		return "", "", fmt.Errorf("service.login: failed to save refresh session: %w", err)
	}

	return accessToken, refreshToken, nil
}

// Проверка токенов, отзыв и выдача новой пары

func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken, fingerprint string) (string, string, error) {
	tokenHash := s.refreshManager.Hash(refreshToken)

	session, err := s.tokenRepo.GetRefreshSession(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, domain.ErrRefreshTokenNotFound) {
			return "", "", domain.ErrInvalidCredentials // Для безопасности отдаем эту ошибку
		}

		return "", "", fmt.Errorf("service.refreshtokens failed to get refresh session: %w", err)
	}

	// Защита от reuse attack

	if session.IsRevoked {

		s.log.Warn("Potential reuse attack, all family tokens is revoked",
			"userID", session.UserID,
			"familyID", session.FamilyID,
		)

		// Отзываем все токены данной семьи
		err := s.tokenRepo.RevokeAllFamilyTokens(ctx, session.FamilyID)
		if err != nil {
			s.log.Error("Failed to revoke tokens after reuse attack!", "error", err)
		}

		return "", "", domain.ErrTokenRevoked
	}

	// Проверка фингерпринта(useragent у браузера)

	if fingerprint != session.Fingerprint {
		s.log.Warn("fingerprint mismatch on refresh token",
			"userID", session.UserID,
			"familyID", session.FamilyID,
		)

		err := s.tokenRepo.RevokeRefreshToken(ctx, tokenHash)
		if err != nil {
			s.log.Error("Failed to revoke refresh token after fingerprint mismatch", "error", err)
		}

		return "", "", domain.ErrTokenRevoked
	}

	// Проверка на срок годности

	if time.Now().After(session.ExpiresAt) {
		err := s.tokenRepo.RevokeRefreshToken(ctx, tokenHash)
		if err != nil {
			return "", "", fmt.Errorf("service.RefreshTokens failed to revoke expired refresh token: %w", err)
		}

		return "", "", domain.ErrTokenExpired
	}

	// Отзываем старый токен

	if err := s.tokenRepo.RevokeRefreshToken(ctx, tokenHash); err != nil {
		return "", "", fmt.Errorf("failed to revoke refresh old token: %w", err)
	}

	// Генерируем новую пару
	newAccessToken, err := s.tokenManager.GenerateNewAccessToken(session.UserID, s.cfg.JWT.AccessTokenTTL)
	if err != nil {
		return "", "", fmt.Errorf("service.RefreshTokens failed to generate access token: %w", err)
	}

	newRefreshToken, err := s.refreshManager.NewRefreshToken()
	if err != nil {
		return "", "", fmt.Errorf("service.RefreshTokens failed to generate new refresh token: %w", err)
	}

	// новая сессия с той же семьей

	newSession := domain.RefreshSession{
		TokenHash:   s.refreshManager.Hash(newRefreshToken),
		UserID:      session.UserID,
		FamilyID:    session.FamilyID,
		Fingerprint: fingerprint,
		ExpiresAt:   time.Now().Add(s.cfg.JWT.RefreshTokenTTL),
		IsRevoked:   false,
		CreatedAt:   time.Now(),
	}

	if err := s.tokenRepo.CreateRefreshSession(ctx, newSession); err != nil {
		return "", "", fmt.Errorf("service.RefreshTokens failed to create refresh session: %w", err)
	}

	return newAccessToken, newRefreshToken, nil
}

// logout с текущего устройства

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := s.refreshManager.Hash(refreshToken)

	if err := s.tokenRepo.RevokeRefreshToken(ctx, tokenHash); err != nil {
		return fmt.Errorf("service.logout failed to revoke refresh token(logout): %w", err)
	}

	return nil
}

// logout со всех устройств

func (s *AuthService) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	if err := s.tokenRepo.RevokeAllUserTokens(ctx, userID); err != nil {
		return fmt.Errorf("service.logoutAll failed to logout: %w", err)
	}

	return nil
}

// юзернеймы для chat.GetMessages

func (s *AuthService) GetUsernamesByIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return s.userRepo.GetUsernamesByIDs(ctx, userIDs)
}
