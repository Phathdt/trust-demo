package repositories_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"trust-demo/migrations"
	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
	"trust-demo/modules/task/infrastructure/repositories"
)

// Runtime verification against a real Postgres; skipped when TEST_DATABASE_URL is unset.
// Projects are created with raw SQL so this module never imports the project module.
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
	t.Cleanup(pool.Close) // registered first, so it runs after the project cleanups below
	p, err := migrations.NewProvider(stdlib.OpenDBFromPool(pool))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatal(err)
	}
	newProject := func(name string) int64 {
		var id int64
		if err := pool.QueryRow(ctx, "INSERT INTO projects (name) VALUES ($1) RETURNING id", name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, "DELETE FROM projects WHERE id = $1", id); err != nil {
				t.Errorf("cleanup project %d: %v", id, err)
			}
		})
		return id
	}
	repo := repositories.NewTaskRepository(pool)
	projectA, projectB := newProject("repo-test-a"), newProject("repo-test-b")

	created, err := repo.Create(ctx, projectA, "integration")
	if err != nil || created.Status != entities.StatusTodo || created.ProjectID != projectA {
		t.Fatalf("create: %+v, %v", created, err)
	}
	if _, err := repo.Create(ctx, projectB, "other project"); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.Create(ctx, projectA+projectB+1_000_000, "orphan"); !errors.Is(err, exceptions.ErrProjectNotFound) {
		t.Fatalf("unknown project: want ErrProjectNotFound, got %v", err)
	}

	onlyA, err := repo.List(ctx, &projectA)
	if err != nil || len(onlyA) != 1 || onlyA[0].ID != created.ID {
		t.Fatalf("list by project: %+v, %v", onlyA, err)
	}

	updated, err := repo.UpdateStatus(ctx, created.ID, entities.StatusDone)
	if err != nil || updated.Status != entities.StatusDone {
		t.Fatalf("update: %+v, %v", updated, err)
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

	// Deleting a project cascades to its tasks.
	if _, err := pool.Exec(ctx, "DELETE FROM projects WHERE id = $1", projectB); err != nil {
		t.Fatal(err)
	}
	if all, err := repo.List(ctx, &projectB); err != nil || len(all) != 0 {
		t.Fatalf("cascade: %+v, %v", all, err)
	}
}
