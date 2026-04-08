package handler

import (
	"github.com/go-playground/validator/v10"
)

func validationDetails(err error) []ErrorDetail {
	if ve, ok := err.(validator.ValidationErrors); ok {
		details := make([]ErrorDetail, 0, len(ve))
		for _, fe := range ve {
			details = append(details, ErrorDetail{
				Field:   fe.Field(),
				Message: fe.Tag(),
			})
		}
		return details
	}
	return nil
}
