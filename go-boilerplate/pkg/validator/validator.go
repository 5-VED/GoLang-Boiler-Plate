package validator

import (
	"fmt"
	"reflect"

	"github.com/go-playground/validator/v10"
)

// FieldError is a single validation failure for a specific field.
type FieldError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// Validator wraps go-playground/validator with human-readable messages.
type Validator struct {
	v *validator.Validate
}

// New creates a Validator with sensible defaults.
func New() *Validator {
	v := validator.New()

	// Use JSON tag names instead of struct field names in error output
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		return fld.Tag.Get("json")
	})

	return &Validator{v: v}
}

// Struct validates a struct and returns a slice of FieldErrors or nil.
func (vl *Validator) Struct(s interface{}) []FieldError {
	err := vl.v.Struct(s)
	if err == nil {
		return nil
	}

	var errs []FieldError
	for _, e := range err.(validator.ValidationErrors) {
		errs = append(errs, FieldError{
			Field:   e.Field(),
			Tag:     e.Tag(),
			Message: humanize(e),
		})
	}
	return errs
}

// humanize converts a ValidationError into a readable message.
func humanize(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", e.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", e.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", e.Field(), e.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", e.Field(), e.Param())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", e.Field())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", e.Field(), e.Param())
	default:
		return fmt.Sprintf("%s failed validation (%s)", e.Field(), e.Tag())
	}
}
