// Package entities holds the task domain model and its invariants.
package entities

import (
	"strings"
	"time"

	"trust-demo/modules/task/domain/exceptions"
)

type Status string

const (
	StatusTodo  Status = "todo"
	StatusDoing Status = "doing"
	StatusDone  Status = "done"
)

type Task struct {
	ID        int64
	Title     string
	Status    Status
	CreatedAt time.Time
}

// ParseStatus converts untrusted input into a Status or returns ErrInvalidStatus.
func ParseStatus(s string) (Status, error) {
	switch st := Status(s); st {
	case StatusTodo, StatusDoing, StatusDone:
		return st, nil
	}
	return "", exceptions.ErrInvalidStatus
}

// NormalizeTitle trims the title and rejects blank ones.
func NormalizeTitle(title string) (string, error) {
	t := strings.TrimSpace(title)
	if t == "" {
		return "", exceptions.ErrInvalidTitle
	}
	return t, nil
}
