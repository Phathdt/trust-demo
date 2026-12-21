package repositories_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"trust-demo/migrations"
	"trust-demo/modules/user/domain/exceptions"
	"trust-demo/modules/user/infrastructure/repositories"
)

// Runtime verification against a real Postgres; skipped when TEST_DATABASE_URL is unset.
// Projects, memberships and tasks are created with raw SQL so this module never imports the others.
func TestRepositoryAgainstPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close) // registered first, so it runs last
	p, err := migrations.NewProvider(stdlib.OpenDBFromPool(pool))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatal(err)
	}
	repo := repositories.NewUserRepository(pool)

	created, err := repo.Create(ctx, "Ada", "user-repo-ada@example.com")
	if err != nil || created.Email != "user-repo-ada@example.com" {
		t.Fatalf("create: %+v, %v", created, err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", created.ID); err != nil {
			t.Errorf("cleanup user %d: %v", created.ID, err)
		}
	})
	if _, err := repo.Create(ctx, "Other", "user-repo-ada@example.com"); !errors.Is(err, exceptions.ErrEmailTaken) {
		t.Fatalf("duplicate email: want ErrEmailTaken, got %v", err)
	}
	updated, err := repo.Update(ctx, created.ID, "Ada L.", "user-repo-ada2@example.com")
	if err != nil || updated.Name != "Ada L." || updated.Email != "user-repo-ada2@example.com" {
		t.Fatalf("update: %+v, %v", updated, err)
	}
	if all, err := repo.List(ctx); err != nil || len(all) == 0 {
		t.Fatalf("list: %+v, %v", all, err)
	}

	// A user who still has tasks assigned cannot be deleted.
	var projectID int64
	if err := pool.QueryRow(ctx, "INSERT INTO projects (name) VALUES ('user-repo-project') RETURNING id").Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM projects WHERE id = $1", projectID); err != nil {
			t.Errorf("cleanup project %d: %v", projectID, err)
		}
	})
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
