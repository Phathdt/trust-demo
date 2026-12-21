// Package entities holds the comment domain model and its invariants.
package entities

import (
	"strings"
	"time"
	"unicode/utf8"

	"trust-demo/modules/comment/domain/exceptions"
)

const maxBodyLen = 2000

type Comment struct {
	ID     int64
	TaskID int64
	// AuthorID is nil once the author has been removed from the project; the comment stays.
	AuthorID  *int64
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NormalizeBody trims the body and enforces the 1-2000 character rule.
func NormalizeBody(body string) (string, error) {
	b := strings.TrimSpace(body)
	if l := utf8.RuneCountInString(b); l == 0 || l > maxBodyLen {
		return "", exceptions.ErrInvalidBody
	}
	return b, nil
}

// ValidateAuthorID rejects ids that can never reference a user.
func ValidateAuthorID(id int64) error {
	if id <= 0 {
		return exceptions.ErrInvalidAuthor
	}
	return nil
}
