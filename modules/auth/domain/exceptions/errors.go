// Package exceptions defines auth domain errors; outer layers map them to transport codes.
package exceptions

import "errors"

var (
	ErrInvalidName        = errors.New("name must be 1-100 characters")
	ErrInvalidEmail       = errors.New("email must look like name@domain and be at most 254 characters")
	ErrWeakPassword       = errors.New("password must be 8-72 bytes")
	ErrEmailTaken         = errors.New("email is already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthorized       = errors.New("missing or invalid access token")
)
