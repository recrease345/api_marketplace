package transport

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"marketplace/auth/internal/domain"
	"marketplace/pkg/auth"
	"marketplace/pkg/response"
	"marketplace/pkg/validator"
	"net/http"
	"strings"
)

const (
	// Размер входящего jsonа
	maxBodyBytes = 1048576 // 1 мб
)

type AuthHandler struct {
	service   AuthUseCase
	log       *slog.Logger
	validator *validator.Validator
}

func NewAuthHandler(service AuthUseCase, log *slog.Logger, validator *validator.Validator) *AuthHandler {
	return &AuthHandler{
		service:   service,
		log:       log,
		validator: validator,
	}
}

// Обработка регистрации
// @Summary      Register
// @Description  Register new user
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        input body RegisterReq true "User registration data"
// @Success      201 {object} RegResponse
// @Failure      400 {object} ErrorResponse
// @Failure      409 {object} ErrorResponse
// @Router       /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// Ограничение размера тела запроса
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	// Проверка content type хеддера
	if !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		response.Error(w, http.StatusUnsupportedMediaType, "Content-Type must be 'application/json'")
		return
	}

	var req RegisterReq

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			response.Error(w, http.StatusRequestEntityTooLarge, "http request body too large")
			return
		}
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := h.validator.Validate(req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	userID, err := h.service.Register(r.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrUserExists) {
			response.Error(w, http.StatusConflict, "user with this email or username already exists")
			return
		}
		h.log.Error("failed to registrate user", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := RegResponse{
		UserID: userID,
	}

	response.Success(w, http.StatusCreated, resp)
}

// Обработка входа login
// @Summary Login
// @Description login user and get token pair
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body LoginReq true "User login data"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	// проверка content type хеддера
	if !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		response.Error(w, http.StatusUnsupportedMediaType, "Content-Type must be 'application/json'")
		return
	}

	var req LoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			response.Error(w, http.StatusRequestEntityTooLarge, "json body too large")
			return
		}
		response.Error(w, http.StatusBadRequest, "invalid json body")
		return
	}

	if err := h.validator.Validate(req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	fingerprint := r.UserAgent()

	accessToken, refreshToken, err := h.service.Login(r.Context(), req.Email, req.Password, fingerprint)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			response.Error(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		h.log.Error("failed to login user", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/v1/auth",
		MaxAge:   int(h.service.GetRefreshTokenTTL().Seconds()),
		HttpOnly: true,
		Secure:   false, // в проде поменятть на true
		SameSite: http.SameSiteStrictMode,
	}

	http.SetCookie(w, cookie)

	resp := LoginResponse{
		AccessToken: accessToken,
	}

	response.Success(w, http.StatusOK, resp)
}

// Обработка обновления токенов
// @Summary Refresh
// @Description Refresh access and refresh tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Success 200 {object} RefreshResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "refresh token is missing")
		return
	}

	fingerprint := r.UserAgent()

	accessToken, refreshToken, err := h.service.RefreshTokens(r.Context(), cookie.Value, fingerprint)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}

	newCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/v1/auth",
		MaxAge:   int(h.service.GetRefreshTokenTTL().Seconds()),
		HttpOnly: true,
		Secure:   false, // в проде true
		SameSite: http.SameSiteStrictMode,
	}

	http.SetCookie(w, newCookie)

	resp := RefreshResponse{
		AccessToken: accessToken,
	}

	response.Success(w, http.StatusOK, resp)
}

// Выход с текщего устройства
// @Summary Logout
// @Description Logout user from current device
// @Tags Auth
// @Produce json
// @Success 200 {string} string "OK"
// @Failure 401 {object} ErrorResponse
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "refresh token is missing")
		return
	}

	if err := h.service.Logout(r.Context(), cookie.Value); err != nil {
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	// Удаляем куку
	delCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth",
		MaxAge:   -1,
		HttpOnly: true,
	}

	http.SetCookie(w, delCookie)

	response.Success(w, http.StatusOK, "user is logged out")
}

// выход со всех устройств
// @Summary      Logout All
// @Description  Logout user from all devices
// @Tags         Auth
// @Produce      json
// @Success      200  {string}  string "OK"
// @Failure      401  {object}  ErrorResponse
// @Security     BearerAuth
// @Router       /auth/logout-all [post]
func (h *AuthHandler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "user not found in context")
		return
	}

	if err := h.service.LogoutAll(r.Context(), userID); err != nil {
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	// Удаляем куку
	delCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth",
		MaxAge:   -1,
		HttpOnly: true,
	}

	http.SetCookie(w, delCookie)

	response.Success(w, http.StatusOK, "logged out from all device")
}
