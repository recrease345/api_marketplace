package transportHTTP

// Запросы

type CreateProductReq struct {
	Name        string  `json:"name" example:"Gopher plushie" validate:"required,min=3,max=100"`
	Description *string `json:"description" example:"plushie toy is the mascot of Golang"`
	Price       int     `json:"price" example:"15000" validate:"required"`
	Quantity    int     `json:"quantity" example:"3"`
}

// ответы
