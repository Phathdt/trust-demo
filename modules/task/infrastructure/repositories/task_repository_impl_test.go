//go:build integration

package repositories_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"trust-demo/internal/testdb"
	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
	"trust-demo/modules/task/infrastructure/repositories"
)

// Runs against a throwaway Postgres (testcontainers). Users, projects and memberships are
// created with raw SQL so this module never imports the others.
func TestRepositoryAgainstPostgres(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)

	insert := func(query string, args ...any) int64 {
		var id int64
		if err := pool.QueryRow(ctx, query, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	newUser := func(email string) int64 {
		return insert("INSERT INTO users (name, email) VALUES ('repo test', $1) RETURNING id", email)
	}
	newProject := func(name string) int64 {
		return insert("INSERT INTO projects (name) VALUES ($1) RETURNING id", name)
	}
	join := func(projectID, userID int64) {
		if _, err := pool.Exec(ctx, "INSERT INTO project_members (project_id, user_id) VALUES ($1, $2)", projectID, userID); err != nil {
			t.Fatal(err)
		}
	}

	member, outsider, other := newUser("member@example.com"), newUser("outsider@example.com"), newUser("other@example.com")
	projectA, projectB := newProject("a"), newProject("b")
	join(projectA, member)
	join(projectA, other)
	join(projectB, member)
	repo := repositories.NewTaskRepository(pool)

	created, err := repo.Create(ctx, projectA, member, "integration")
	if err != nil || created.Status != entities.StatusTodo || created.ProjectID != projectA || created.AssigneeID != member {
		t.Fatalf("create: %+v, %v", created, err)
	}
	if _, err := repo.Create(ctx, projectB, member, "other project"); err != nil {
		t.Fatal(err)
	}

	// Assignee must belong to the task's project.
	if _, err := repo.Create(ctx, projectA, outsider, "x"); !errors.Is(err, exceptions.ErrAssigneeNotMember) {
		t.Fatalf("non-member assignee: want ErrAssigneeNotMember, got %v", err)
	}
	// An unknown project fails the project key and the member key; either error is correct.
	if _, err := repo.Create(ctx, projectA+projectB+1_000_000, member, "orphan"); !errors.Is(err, exceptions.ErrProjectNotFound) &&
		!errors.Is(err, exceptions.ErrAssigneeNotMember) {
		t.Fatalf("unknown project: want ErrProjectNotFound or ErrAssigneeNotMember, got %v", err)
	}

	onlyA, err := repo.List(ctx, &projectA)
	if err != nil || len(onlyA) != 1 || onlyA[0].ID != created.ID {
		t.Fatalf("list by project: %+v, %v", onlyA, err)
	}
	if all, err := repo.List(ctx, nil); err != nil || len(all) != 2 {
		t.Fatalf("list without filter: %+v, %v", all, err)
	}

	// Reassigning keeps the membership rule: only members of the task's project qualify.
	moved, err := repo.UpdateAssignee(ctx, created.ID, other)
	if err != nil || moved.AssigneeID != other {
		t.Fatalf("reassign to member: %+v, %v", moved, err)
	}
	if _, err := repo.UpdateAssignee(ctx, created.ID, outsider); !errors.Is(err, exceptions.ErrAssigneeNotMember) {
		t.Fatalf("reassign to non-member: want ErrAssigneeNotMember, got %v", err)
	}
	if _, err := repo.UpdateAssignee(ctx, created.ID+1_000_000, member); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("reassign unknown task: want ErrNotFound, got %v", err)
	}
	if _, err := repo.UpdateAssignee(ctx, created.ID, member); err != nil {
		t.Fatal(err)
	}

	// A member with assigned tasks cannot be removed from the project.
	if _, err := pool.Exec(ctx, "DELETE FROM project_members WHERE project_id = $1 AND user_id = $2", projectA, member); err == nil {
		t.Fatal("removing a member with assigned tasks should be rejected by the database")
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

// The database refuses what the domain would refuse, so a writer that skips the service still
// cannot store an over-long title.
func TestDatabaseRejectsOverLongTitle(t *testing.T) {
	pool := testdb.New(t)
	_, err := pool.Exec(context.Background(),
		"INSERT INTO tasks (project_id, assignee_id, title) VALUES (1, 1, $1)", strings.Repeat("t", 201))
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "tasks_title_length" {
		t.Fatalf("want tasks_title_length violation, got %v", err)
	}
}
