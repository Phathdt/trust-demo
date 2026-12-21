// Package entities holds the task domain model and its invariants.
package entities

import (
	"strings"
	"time"
	"unicode/utf8"

	"trust-demo/modules/task/domain/exceptions"
)

const maxTitleLen = 200

type Status string

const (
	StatusTodo  Status = "todo"
	StatusDoing Status = "doing"
	StatusDone  Status = "done"
)

type Task struct {
	ID         int64
	ProjectID  int64
	AssigneeID int64
	Title      string
	Status     Status
	CreatedAt  time.Time
}

// ParseStatus converts untrusted input into a Status or returns ErrInvalidStatus.
func ParseStatus(s string) (Status, error) {
	switch st := Status(s); st {
	case StatusTodo, StatusDoing, StatusDone:
		return st, nil
	}
	return "", exceptions.ErrInvalidStatus
}

// ValidateProjectID rejects ids that can never reference a project.
func ValidateProjectID(id int64) error {
	if id <= 0 {
		return exceptions.ErrInvalidProject
	}
	return nil
}

// ValidateAssigneeID rejects ids that can never reference a user.
func ValidateAssigneeID(id int64) error {
	if id <= 0 {
		return exceptions.ErrInvalidAssignee
	}
	return nil
}

// NormalizeTitle trims the title and enforces the 1-200 character rule.
func NormalizeTitle(title string) (string, error) {
	t := strings.TrimSpace(title)
	if l := utf8.RuneCountInString(t); l == 0 || l > maxTitleLen {
		return "", exceptions.ErrInvalidTitle
	}
	return t, nil
}
