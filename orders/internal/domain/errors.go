package domain

import "errors"

var (
	ErrEmptyOrder      = errors.New("empty order")
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidQuantity = errors.New("item quantity must be greated than zero")
)
