package transportHTTP

import (
	"encoding/json"
	"errors"
	"log/slog"
	"marketplace/orders/internal/domain"
	"marketplace/pkg/response"
	"marketplace/pkg/validator"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

const (
	maxBytesReader = 1048576 // 1mb
)

type Handler struct {
	svc       OrdersService
	log       *slog.Logger
	validator *validator.Validator
}

func NewHandler(svc OrdersService, log *slog.Logger, v *validator.Validator) *Handler {
	return &Handler{
		svc:       svc,
		log:       log,
		validator: v,
	}
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytesReader)

	if !checkContentType(w, r) {
		response.Error(w, http.StatusUnsupportedMediaType, "content-type must be application/json")
		return
	}

	var req CreateOrderReq

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json body")
		return
	}

	if err := h.validator.Validate(req); err != nil {
		h.log.Error("failed to validate json", "json", req, "error", err)
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if len(req.Items) <= 0 {
		response.Error(w, http.StatusBadRequest, "items count must be greater than zero")
		return
	}

	userID := uuid.New() // временный хардкод для тестов(позже будет из контекста)

	var items []domain.OrderItem

	for _, item := range req.Items {
		items = append(items, domain.OrderItem{
			ID:       item.ProductID,
			Quantity: item.Quantity,
		})
	}

	orderID, err := h.svc.CreateOrder(r.Context(), userID, items)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmptyOrder), errors.Is(err, domain.ErrInvalidQuantity):
			response.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrProductNotFound):
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			h.log.Error("failed to create order", "request", req, "error", err)
			response.Error(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	response.Success(w, http.StatusCreated, CreateOrderResponse{OrderID: orderID})
}

// проверка контент тайпа
func checkContentType(w http.ResponseWriter, r *http.Request) bool {
	if !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		response.Error(w, http.StatusUnsupportedMediaType, "content-type must be application/json")
		return false
	}

	return true
}
