// Package exceptions defines user domain errors; outer layers map them to transport codes.
package exceptions

import "errors"

var (
	ErrNotFound     = errors.New("user not found")
	ErrInvalidName  = errors.New("name must be 1-100 characters")
	ErrInvalidEmail = errors.New("email must look like name@domain and be at most 254 characters")
	ErrEmailTaken   = errors.New("email is already used by another user")
	ErrUserInUse    = errors.New("user is still a member of a project with assigned tasks")
)
