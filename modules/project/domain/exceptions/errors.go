// Package exceptions defines project domain errors; outer layers map them to transport codes.
package exceptions

import "errors"

var (
	ErrNotFound           = errors.New("project not found")
	ErrInvalidName        = errors.New("name must be 1-100 characters")
	ErrInvalidDescription = errors.New("description must be at most 2000 characters")

	ErrInvalidUser    = errors.New("user_id must be a positive integer")
	ErrUserNotFound   = errors.New("user does not exist")
	ErrMemberNotFound = errors.New("user is not a member of this project")
	ErrMemberHasTasks = errors.New("member still has assigned tasks in this project")
)
