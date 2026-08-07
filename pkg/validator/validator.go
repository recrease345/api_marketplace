package validator

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

type Validator struct {
	validate *validator.Validate
}

func NewValidator() *Validator {
	return &Validator{validate: validator.New()}
}

// Проверка структуры и возвращение читаемой ошибки
func (v *Validator) Validate(i interface{}) error {
	if err := v.validate.Struct(i); err != nil {
		// Если ошгибка именно валидации то достаем информацию о полях
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, err := range validationErrors {
				// Первая попавшаяся ошибка
				return fmt.Errorf("field '%s' failed on validation '%s'", err.Field(), err.Tag())
			}
		}

		return err
	}

	return nil
}
