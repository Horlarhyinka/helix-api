package utils

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type ValidationError struct {
	Message string
	Details map[string]string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// var validate = validator.New(validator.WithRequiredStructEnabled())
var validate = func() *validator.Validate {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.RegisterValidation("strong_password", validateStrongPassword); err != nil {
		panic(err)
	}
	return validate
}()

func ValidateAndDecodeInto(r *http.Request, v interface{}) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return err
	}
	if err := validate.Struct(v); err != nil {
		var vErrs validator.ValidationErrors
		if errors.As(err, &vErrs) {
			errRes := ValidationError{
				Message: "validation failed",
				Details: make(map[string]string),
			}
			for _, fErr := range vErrs {
				errRes.Details[fErr.Field()] = fErr.Error()
			}
			return &errRes
		}
		return err
	}
	return nil
}
