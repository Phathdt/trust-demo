//go:build integration

package repositories_test

import (
	"context"
	"errors"
	"testing"

	"trust-demo/internal/testdb"
	"trust-demo/modules/auth/domain/exceptions"
	"trust-demo/modules/auth/infrastructure/repositories"
)

// Runs against a throwaway Postgres (testcontainers).
func TestRepositoryAgainstPostgres(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	repo := repositories.NewAccountRepository(pool)

	a, err := repo.Register(ctx, "Ada", "ada@example.com", "hash-1")
	if err != nil || a.ID == 0 || a.Email != "ada@example.com" {
		t.Fatalf("register: %+v, %v", a, err)
	}
	if _, err := repo.Register(ctx, "Other", "ada@example.com", "hash-2"); !errors.Is(err, exceptions.ErrEmailTaken) {
		t.Fatalf("duplicate email: want ErrEmailTaken, got %v", err)
	}

	// A duplicate must not leave a half-registered user behind.
	var users, creds int
	if err := pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM users), (SELECT count(*) FROM credentials)").Scan(&users, &creds); err != nil {
		t.Fatal(err)
	}
	if users != 1 || creds != 1 {
		t.Fatalf("after duplicate: %d users, %d credentials, want 1 and 1", users, creds)
	}

	got, err := repo.GetByEmail(ctx, "ada@example.com")
	if err != nil || got.ID != a.ID || got.PasswordHash != "hash-1" {
		t.Fatalf("get by email: %+v, %v", got, err)
	}
	if _, err := repo.GetByEmail(ctx, "ghost@example.com"); !errors.Is(err, exceptions.ErrInvalidCredentials) {
		t.Fatalf("unknown email: want ErrInvalidCredentials, got %v", err)
	}
	if byID, err := repo.Get(ctx, a.ID); err != nil || byID.Email != "ada@example.com" {
		t.Fatalf("get: %+v, %v", byID, err)
	}

	// A user created without credentials (e.g. via POST /users) cannot log in.
	if _, err := pool.Exec(ctx, "INSERT INTO users (name, email) VALUES ('Bob', 'bob@example.com')"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetByEmail(ctx, "bob@example.com"); !errors.Is(err, exceptions.ErrInvalidCredentials) {
		t.Fatalf("user without credentials: want ErrInvalidCredentials, got %v", err)
	}
}
