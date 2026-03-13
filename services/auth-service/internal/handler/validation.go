package handler

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func validationDetails(err error) []ErrorDetail {
	if err == nil {
		return nil
	}
	var details []ErrorDetail
	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, e := range ve {
			details = append(details, ErrorDetail{
				Field:   e.Field(),
				Message: fmt.Sprintf("%s", e.Tag()),
			})
		}
	}
	if len(details) == 0 {
		details = []ErrorDetail{{Message: err.Error()}}
	}
	return details
}
