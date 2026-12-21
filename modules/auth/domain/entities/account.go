// Package entities holds the auth domain model and its invariants.
package entities

import (
	"strings"
	"time"
	"unicode/utf8"

	"trust-demo/modules/auth/domain/exceptions"
)

const (
	maxNameLen  = 100
	maxEmailLen = 254
	minPassword = 8
	// bcrypt ignores everything after 72 bytes, so longer passwords are rejected, not truncated.
	maxPassword = 72
)

// Account is a user together with the data needed to log in.
type Account struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// NormalizeName trims the name and enforces the 1-100 character rule.
func NormalizeName(name string) (string, error) {
	n := strings.TrimSpace(name)
	if l := utf8.RuneCountInString(n); l == 0 || l > maxNameLen {
		return "", exceptions.ErrInvalidName
	}
	return n, nil
}

// NormalizeEmail trims and lowercases the address and checks the basic local@domain shape.
func NormalizeEmail(email string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(email))
	local, domain, ok := strings.Cut(e, "@")
	if !ok || local == "" || domain == "" || strings.Contains(domain, "@") ||
		strings.ContainsAny(e, " \t\r\n") || len(e) > maxEmailLen {
		return "", exceptions.ErrInvalidEmail
	}
	return e, nil
}

// ValidatePassword enforces the length bounds; it never trims or alters the secret.
func ValidatePassword(password string) error {
	if n := len(password); n < minPassword || n > maxPassword {
		return exceptions.ErrWeakPassword
	}
	return nil
}
