// Package exceptions defines domain errors; outer layers map them to transport codes.
package exceptions

import "errors"

var (
	ErrNotFound          = errors.New("task not found")
	ErrActorNotFound     = errors.New("acting user no longer exists")
	ErrSameAssignee      = errors.New("from_user_id and to_user_id must differ")
	ErrInvalidTitle      = errors.New("title must be 1-200 characters")
	ErrInvalidStatus     = errors.New("status must be one of todo, doing, done")
	ErrInvalidProject    = errors.New("project_id must be a positive integer")
	ErrProjectNotFound   = errors.New("project does not exist")
	ErrInvalidAssignee   = errors.New("assignee_id must be a positive integer")
	ErrAssigneeNotMember = errors.New("assignee must be a member of the project")
)
