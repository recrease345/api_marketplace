package transport

import "github.com/google/uuid"

// ===== Запросы ======

type RegisterReq struct {
	Username string `json:"username" example:"coolnickname" validate:"required,min=3,max=20"`
	Email    string `json:"email" example:"coolemail@example.com" validate:"required,min=3,max=1000"`
	Password string `json:"password" example:"Secret456_" validate:"required,min=6,max=50"`
}

type LoginReq struct {
	Email    string `json:"email" example:"coolemail@example.com" validate:"required"`
	Password string `json:"password" example:"Secret456_" validate:"required"`
}

// ===== Ответы =======

type RegResponse struct {
	UserID uuid.UUID `json:"user_id" example:"123a456-b789c-e3403450"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token" example:"fghfghJHGFIuFHIJFkFIJfi73JF7FjF9FM23mf76fJ"`
}

type RefreshResponse struct {
	AccessToken string `json:"access_token" example:"egkJFjFkKfkfjFjFjEOwkDFfKNMFHEUWMiDjJDuiEiCj"`
}

// для документирования ошибок в Swagger
type ErrorResponse struct {
	Error string `json:"error" example:"some error message"`
}
