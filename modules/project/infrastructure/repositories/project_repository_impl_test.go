package repositories_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"trust-demo/migrations"
	"trust-demo/modules/project/domain/exceptions"
	"trust-demo/modules/project/infrastructure/repositories"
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
	repo := repositories.NewProjectRepository(pool)

	created, err := repo.Create(ctx, "integration", "first")
	if err != nil || created.Name != "integration" || created.Description != "first" {
		t.Fatalf("create: %+v, %v", created, err)
	}
	updated, err := repo.Update(ctx, created.ID, "renamed", "second")
	if err != nil || updated.Name != "renamed" || updated.Description != "second" {
		t.Fatalf("update: %+v, %v", updated, err)
	}
	all, err := repo.List(ctx)
	if err != nil || len(all) == 0 {
		t.Fatalf("list: %+v, %v", all, err)
	}
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, created.ID); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err := repo.Update(ctx, created.ID, "x", ""); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("update missing: want ErrNotFound, got %v", err)
	}
	if err := repo.Delete(ctx, created.ID); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("second delete: want ErrNotFound, got %v", err)
	}
}
