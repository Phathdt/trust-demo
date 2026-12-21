// Package entities holds the project domain model and its invariants.
package entities

import (
	"strings"
	"time"
	"unicode/utf8"

	"trust-demo/modules/project/domain/exceptions"
)

const maxNameLen = 100

type Project struct {
	ID          int64
	Name        string
	Description string
	CreatedAt   time.Time
}

// NormalizeName trims the name and enforces the 1-100 character rule.
func NormalizeName(name string) (string, error) {
	n := strings.TrimSpace(name)
	if l := utf8.RuneCountInString(n); l == 0 || l > maxNameLen {
		return "", exceptions.ErrInvalidName
	}
	return n, nil
}
