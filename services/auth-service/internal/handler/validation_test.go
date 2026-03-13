package handler

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func Test_validationDetails_NilError(t *testing.T) {
	details := validationDetails(nil)
	assert.Nil(t, details)
}

func Test_validationDetails_NonValidationError(t *testing.T) {
	err := errors.New("some error")
	details := validationDetails(err)
	assert.Len(t, details, 1)
	assert.Equal(t, "some error", details[0].Message)
	assert.Empty(t, details[0].Field)
}

func Test_validationDetails_ValidationErrors(t *testing.T) {
	validate := validator.New()
	type req struct {
		Email string `validate:"required,email"`
		Name  string `validate:"min=3"`
	}
	r := req{Email: "invalid-email", Name: "ab"}
	err := validate.Struct(r)
	assert.Error(t, err)
	details := validationDetails(err)
	assert.GreaterOrEqual(t, len(details), 1)
	fields := make(map[string]string)
	for _, d := range details {
		fields[d.Field] = d.Message
	}
	assert.Contains(t, fields, "Email")
}
