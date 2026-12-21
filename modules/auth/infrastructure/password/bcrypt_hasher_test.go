package password_test

import (
	"testing"

	"golang.org/x/crypto/bcrypt"

	"trust-demo/modules/auth/infrastructure/password"
)

func TestHashAndVerify(t *testing.T) {
	h := password.NewBcryptHasher(bcrypt.MinCost)
	hash, err := h.Hash("correct horse")
	if err != nil || hash == "correct horse" {
		t.Fatalf("hash: %q, %v", hash, err)
	}
	if !h.Verify(hash, "correct horse") || h.Verify(hash, "wrong") || h.Verify("", "correct horse") {
		t.Fatal("verify gave a wrong answer")
	}
}
