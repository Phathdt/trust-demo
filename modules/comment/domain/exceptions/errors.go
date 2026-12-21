// Package exceptions defines comment domain errors; outer layers map them to transport codes.
package exceptions

import "errors"

var (
	ErrNotFound        = errors.New("comment not found")
	ErrTaskNotFound    = errors.New("task not found")
	ErrInvalidBody     = errors.New("body must be 1-2000 characters")
	ErrInvalidAuthor   = errors.New("author_id must be a positive integer")
	ErrAuthorNotMember = errors.New("author must be a member of the task's project")
)
