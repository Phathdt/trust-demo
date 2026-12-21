// Package interfaces declares the ports between layers.
package interfaces

import (
	"context"
	"time"

	"trust-demo/modules/auth/domain/entities"
)

// AccountRepository is implemented by the infrastructure layer.
type AccountRepository interface {
	// Register creates the user and its credentials atomically.
	Register(ctx context.Context, name, email, passwordHash string) (entities.Account, error)
	GetByEmail(ctx context.Context, email string) (entities.Account, error)
	Get(ctx context.Context, id int64) (entities.Account, error)
}

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	// Verify reports whether password matches hash.
	Verify(hash, password string) bool
}

// TokenIssuer signs and verifies access tokens.
type TokenIssuer interface {
	Issue(userID int64) (token string, expiresAt time.Time, err error)
	// Parse returns the user id carried by a valid, unexpired token.
	Parse(token string) (int64, error)
}
