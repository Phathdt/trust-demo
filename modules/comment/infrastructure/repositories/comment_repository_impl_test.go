//go:build integration

package repositories_test

import (
	"context"
	"errors"
	"testing"

	"trust-demo/internal/testdb"
	"trust-demo/modules/comment/domain/exceptions"
	"trust-demo/modules/comment/infrastructure/repositories"
)

// Runs against a throwaway Postgres (testcontainers). Users, projects, memberships and tasks are
// created with raw SQL so this module never imports the others.
func TestRepositoryAgainstPostgres(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	repo := repositories.NewCommentRepository(pool)

	insert := func(query string, args ...any) int64 {
		var id int64
		if err := pool.QueryRow(ctx, query, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	exec := func(query string, args ...any) {
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	user := func(email string) int64 {
		return insert("INSERT INTO users (name, email) VALUES ('u', $1) RETURNING id", email)
	}
	project := insert("INSERT INTO projects (name) VALUES ('p') RETURNING id")
	assignee, author, outsider := user("assignee@example.com"), user("author@example.com"), user("outsider@example.com")
	exec("INSERT INTO project_members (project_id, user_id) VALUES ($1, $2), ($1, $3)", project, assignee, author)
	task := insert("INSERT INTO tasks (project_id, assignee_id, title) VALUES ($1, $2, 't') RETURNING id", project, assignee)

	// Create: the project is taken from the task, and the author must be a member of it.
	created, err := repo.Create(ctx, task, author, "first")
	if err != nil || created.TaskID != task || created.AuthorID == nil || *created.AuthorID != author || created.Body != "first" {
		t.Fatalf("create: %+v, %v", created, err)
	}
	if _, err := repo.Create(ctx, task, outsider, "x"); !errors.Is(err, exceptions.ErrAuthorNotMember) {
		t.Fatalf("non-member author: want ErrAuthorNotMember, got %v", err)
	}
	if _, err := repo.Create(ctx, task+1_000_000, author, "x"); !errors.Is(err, exceptions.ErrTaskNotFound) {
		t.Fatalf("unknown task: want ErrTaskNotFound, got %v", err)
	}
	if _, err := repo.Create(ctx, task, author, "second"); err != nil {
		t.Fatal(err)
	}

	if ok, err := repo.TaskExists(ctx, task); err != nil || !ok {
		t.Fatalf("task exists: %v, %v", ok, err)
	}
	if ok, err := repo.TaskExists(ctx, task+1_000_000); err != nil || ok {
		t.Fatalf("unknown task exists: %v, %v", ok, err)
	}
	list, err := repo.ListByTask(ctx, task)
	if err != nil || len(list) != 2 || list[0].Body != "first" || list[1].Body != "second" {
		t.Fatalf("list: %+v, %v", list, err)
	}

	updated, err := repo.UpdateBody(ctx, created.ID, "edited")
	if err != nil || updated.Body != "edited" || updated.UpdatedAt.Before(updated.CreatedAt) {
		t.Fatalf("update: %+v, %v", updated, err)
	}
	if _, err := repo.UpdateBody(ctx, created.ID+1_000_000, "x"); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("update missing: want ErrNotFound, got %v", err)
	}

	// Removing the author from the project keeps the comment and clears only the author.
	exec("DELETE FROM project_members WHERE project_id = $1 AND user_id = $2", project, author)
	orphaned, err := repo.Get(ctx, created.ID)
	if err != nil || orphaned.AuthorID != nil || orphaned.Body != "edited" {
		t.Fatalf("after author removal: %+v, %v", orphaned, err)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, created.ID); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("second delete: want ErrNotFound, got %v", err)
	}

	// Deleting the task deletes its remaining comments.
	exec("DELETE FROM tasks WHERE id = $1", task)
	if list, err := repo.ListByTask(ctx, task); err != nil || len(list) != 0 {
		t.Fatalf("cascade: %+v, %v", list, err)
	}
}
