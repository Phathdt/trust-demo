// Package password implements the PasswordHasher port with bcrypt.
package password

import (
	"golang.org/x/crypto/bcrypt"

	"trust-demo/modules/auth/domain/interfaces"
)

type bcryptHasher struct{ cost int }

// NewBcryptHasher returns a hasher with the given bcrypt cost (bcrypt.DefaultCost is a sane default).
func NewBcryptHasher(cost int) interfaces.PasswordHasher { return &bcryptHasher{cost: cost} }

func (h *bcryptHasher) Hash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	return string(b), err
}

func (h *bcryptHasher) Verify(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
