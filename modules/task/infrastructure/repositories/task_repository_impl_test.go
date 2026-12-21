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
	defer pool.Close()
	p, err := migrations.NewProvider(stdlib.OpenDBFromPool(pool))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatal(err)
	}
	repo := repositories.NewTaskRepository(pool)

	created, err := repo.Create(ctx, "integration")
	if err != nil || created.Status != entities.StatusTodo {
		t.Fatalf("create: %+v, %v", created, err)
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
}
