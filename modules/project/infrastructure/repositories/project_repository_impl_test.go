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
// Users and tasks are created with raw SQL so this module never imports the others.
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
	repo := repositories.NewProjectRepository(pool)

	// Created before the project so the user is deleted after it (cleanups are last-in-first-out).
	var userID int64
	if err := pool.QueryRow(ctx, "INSERT INTO users (name, email) VALUES ('member', 'project-repo-member@example.com') RETURNING id").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", userID); err != nil {
			t.Errorf("cleanup user %d: %v", userID, err)
		}
	})

	created, err := repo.Create(ctx, "integration", "first")
	if err != nil || created.Name != "integration" || created.Description != "first" {
		t.Fatalf("create: %+v, %v", created, err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM projects WHERE id = $1", created.ID); err != nil {
			t.Errorf("cleanup project %d: %v", created.ID, err)
		}
	})
	updated, err := repo.Update(ctx, created.ID, "renamed", "second")
	if err != nil || updated.Name != "renamed" || updated.Description != "second" {
		t.Fatalf("update: %+v, %v", updated, err)
	}

	// Members: add is idempotent, unknown ids map to domain errors, removal respects assigned tasks.
	m, err := repo.AddMember(ctx, created.ID, userID)
	if err != nil || m.UserID != userID || m.Email != "project-repo-member@example.com" {
		t.Fatalf("add member: %+v, %v", m, err)
	}
	if _, err := repo.AddMember(ctx, created.ID, userID); err != nil {
		t.Fatalf("add member twice: %v", err)
	}
	if ms, err := repo.ListMembers(ctx, created.ID); err != nil || len(ms) != 1 {
		t.Fatalf("list members: %+v, %v", ms, err)
	}
	if _, err := repo.AddMember(ctx, created.ID, userID+1_000_000); !errors.Is(err, exceptions.ErrUserNotFound) {
		t.Fatalf("unknown user: want ErrUserNotFound, got %v", err)
	}
	if _, err := repo.AddMember(ctx, created.ID+1_000_000, userID); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("unknown project: want ErrNotFound, got %v", err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO tasks (project_id, assignee_id, title) VALUES ($1, $2, 'blocks removal')", created.ID, userID); err != nil {
		t.Fatal(err)
	}
	if err := repo.RemoveMember(ctx, created.ID, userID); !errors.Is(err, exceptions.ErrMemberHasTasks) {
		t.Fatalf("remove assigned member: want ErrMemberHasTasks, got %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM tasks WHERE project_id = $1", created.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.RemoveMember(ctx, created.ID, userID); err != nil {
		t.Fatal(err)
	}
	if err := repo.RemoveMember(ctx, created.ID, userID); !errors.Is(err, exceptions.ErrMemberNotFound) {
		t.Fatalf("remove twice: want ErrMemberNotFound, got %v", err)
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
