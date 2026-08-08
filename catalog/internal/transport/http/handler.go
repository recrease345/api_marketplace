package transportHTTP

import (
	"encoding/json"
	"log/slog"
	"marketplace/catalog/internal/domain"
	"marketplace/pkg/response"
	"marketplace/pkg/validator"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

const (
	maxBytesReader = 1048576 // 1 mb
)

type Handler struct {
	svc       CatalogService
	log       *slog.Logger
	validator *validator.Validator
}

func NewHandler(svc CatalogService, log *slog.Logger, validator *validator.Validator) *Handler {
	return &Handler{svc: svc, log: log, validator: validator}
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytesReader)

	if !checkContentType(w, r) {
		response.Error(w, http.StatusUnsupportedMediaType, "content-type must be application/json")
		return
	}

	var req CreateProductReq

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Error("failed to decode json body", "error", err)
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := h.validator.Validate(req); err != nil {
		response.Error(w, http.StatusBadRequest, "failed to validate request")
		return
	}

	var description string

	if req.Description != nil {
		description = *req.Description
	}

	product := domain.Product{
		Name:        req.Name,
		Description: description,
		Price:       req.Price,
	}

	id, err := h.svc.CreateProduct(r.Context(), product, req.Quantity)
	if err != nil {
		h.log.Error("failed to create product", "req", req, "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.Success(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

// проверка контент тайпа
func checkContentType(w http.ResponseWriter, r *http.Request) bool {
	if !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		response.Error(w, http.StatusUnsupportedMediaType, "content-type must be application/json")
		return false
	}

	return true
}
