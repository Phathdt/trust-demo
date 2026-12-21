// Package entities holds the project domain model and its invariants.
package entities

import (
	"strings"
	"time"
	"unicode/utf8"

	"trust-demo/modules/project/domain/exceptions"
)

const (
	maxNameLen        = 100
	maxDescriptionLen = 2000
)

type Project struct {
	ID          int64
	Name        string
	Description string
	CreatedAt   time.Time
}

// Member is a user that belongs to a project; identity data is copied by the query, not imported.
type Member struct {
	UserID int64
	Name   string
	Email  string
}

// ValidateUserID rejects ids that can never reference a user.
func ValidateUserID(id int64) error {
	if id <= 0 {
		return exceptions.ErrInvalidUser
	}
	return nil
}

// ValidateDescription enforces the 2000 character cap; the text itself is stored as given.
func ValidateDescription(description string) error {
	if utf8.RuneCountInString(description) > maxDescriptionLen {
		return exceptions.ErrInvalidDescription
	}
	return nil
}

// NormalizeName trims the name and enforces the 1-100 character rule.
func NormalizeName(name string) (string, error) {
	n := strings.TrimSpace(name)
	if l := utf8.RuneCountInString(n); l == 0 || l > maxNameLen {
		return "", exceptions.ErrInvalidName
	}
	return n, nil
}
