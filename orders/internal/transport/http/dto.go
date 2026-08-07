package transportHTTP

import "github.com/google/uuid"

// запросы
type CreateOrderReq struct {
	Items []struct {
		ProductID uuid.UUID `json:"product_id" example:"ey-34fs90t-f271-0" validate:"required"`
		Quantity  int       `json:"quantity" example:"2" validate:"required,min=1,max=2"`
	} `json:"items" validate:"required"`
}

// ответы

type CreateOrderResponse struct {
	OrderID uuid.UUID `json:"order_id"`
}
