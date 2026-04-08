package service

import (
	"errors"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAdminNotActive     = errors.New("admin account is inactive")
	ErrAdminNotFound      = errors.New("admin not found")
)
