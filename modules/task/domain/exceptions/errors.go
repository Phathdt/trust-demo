// Package exceptions defines domain errors; outer layers map them to transport codes.
package exceptions

import "errors"

var (
	ErrNotFound      = errors.New("task not found")
	ErrInvalidTitle  = errors.New("title must not be blank")
	ErrInvalidStatus = errors.New("status must be one of todo, doing, done")
)
