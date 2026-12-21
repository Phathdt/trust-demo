package handlers

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// StructValidator checks the `validate` tags on request DTOs. Fiber calls it from
// c.Bind().JSON, so every handler validates its body before the service sees it.
//
// Tags check shape only (required, ranges, formats). Domain rules such as trimming, blank names
// and password bytes stay in the module's entities, which remain the final authority.
type StructValidator struct {
	v *validator.Validate
}

// NewValidator returns the validator to pass as fiber.Config.StructValidator.
func NewValidator() *StructValidator {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Report fields by their JSON name, which is what API clients actually send.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
	return &StructValidator{v: v}
}

func (s *StructValidator) Validate(out any) error { return s.v.Struct(out) }

// fieldError is one failed rule in a 422 response.
type fieldError struct {
	Field string `json:"field"`
	Rule  string `json:"rule"`
}

func fieldErrors(errs validator.ValidationErrors) []fieldError {
	out := make([]fieldError, 0, len(errs))
	for _, e := range errs {
		out = append(out, fieldError{Field: e.Field(), Rule: e.Tag()})
	}
	return out
}
