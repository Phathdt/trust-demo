//go:build integration

package repositories_test

import (
	"context"
	"errors"
	"testing"

	"trust-demo/internal/testdb"
	"trust-demo/modules/user/domain/exceptions"
	"trust-demo/modules/user/infrastructure/repositories"
)

// Runs against a throwaway Postgres (testcontainers). Projects, memberships and tasks are created
// with raw SQL so this module never imports the others.
func TestRepositoryAgainstPostgres(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	repo := repositories.NewUserRepository(pool)

	created, err := repo.Create(ctx, "Ada", "ada@example.com")
	if err != nil || created.Email != "ada@example.com" {
		t.Fatalf("create: %+v, %v", created, err)
	}
	if _, err := repo.Create(ctx, "Other", "ada@example.com"); !errors.Is(err, exceptions.ErrEmailTaken) {
		t.Fatalf("duplicate email: want ErrEmailTaken, got %v", err)
	}
	updated, err := repo.Update(ctx, created.ID, "Ada L.", "ada2@example.com")
	if err != nil || updated.Name != "Ada L." || updated.Email != "ada2@example.com" {
		t.Fatalf("update: %+v, %v", updated, err)
	}
	if all, err := repo.List(ctx); err != nil || len(all) != 1 {
		t.Fatalf("list: %+v, %v", all, err)
	}

	// A user who still has tasks assigned cannot be deleted.
	var projectID int64
	if err := pool.QueryRow(ctx, "INSERT INTO projects (name) VALUES ('p') RETURNING id").Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO project_members (project_id, user_id) VALUES ($1, $2)", projectID, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO tasks (project_id, assignee_id, title) VALUES ($1, $2, 'busy')", projectID, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, created.ID); !errors.Is(err, exceptions.ErrUserInUse) {
		t.Fatalf("delete assigned user: want ErrUserInUse, got %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM tasks WHERE project_id = $1", projectID); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, created.ID); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := repo.Delete(ctx, created.ID); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("second delete: want ErrNotFound, got %v", err)
	}
}
