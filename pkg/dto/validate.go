package dto

import "github.com/go-playground/validator/v10"

var validate = validator.New()

// Validate runs struct-tag validation; handlers map failures to 400.
func Validate(v any) error {
	return validate.Struct(v)
}
