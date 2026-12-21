//go:build integration

package repositories_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"trust-demo/internal/testdb"
	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
	"trust-demo/modules/task/domain/interfaces"
	"trust-demo/modules/task/infrastructure/repositories"
)

// seed creates one user, one project and the membership with raw SQL (this module never imports
// the others) and returns their ids.
func seed(t *testing.T, pool *pgxpool.Pool) (userID, projectID int64) {
	t.Helper()
	ctx := context.Background()
	if err := pool.QueryRow(ctx, "INSERT INTO users (name, email) VALUES ('u', 'u@example.com') RETURNING id").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "INSERT INTO projects (name) VALUES ('p') RETURNING id").Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO project_members (project_id, user_id) VALUES ($1, $2)", projectID, userID); err != nil {
		t.Fatal(err)
	}
	return userID, projectID
}

func count(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestUnitOfWorkCommitsTaskAndEventTogether(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	user, project := seed(t, pool)

	err := repositories.NewUnitOfWork(pool).Do(ctx, func(ctx context.Context, r interfaces.Repositories) error {
		task, err := r.Tasks.Create(ctx, project, user, "x")
		if err != nil {
			return err
		}
		_, err = r.Events.Record(ctx, task.ID, user, entities.EventCreated, "", "todo")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if count(t, pool, "tasks") != 1 || count(t, pool, "task_events") != 1 {
		t.Fatalf("want 1 task and 1 event, got %d and %d", count(t, pool, "tasks"), count(t, pool, "task_events"))
	}
}

// A task written earlier in the transaction must disappear when a later write fails.
func TestUnitOfWorkRollsBackAcrossTables(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	user, project := seed(t, pool)
	uow := repositories.NewUnitOfWork(pool)

	t.Run("later write violates a constraint", func(t *testing.T) {
		err := uow.Do(ctx, func(ctx context.Context, r interfaces.Repositories) error {
			task, err := r.Tasks.Create(ctx, project, user, "x")
			if err != nil {
				return err
			}
			// "bogus" is not an allowed kind, so the CHECK constraint rejects the event.
			_, err = r.Events.Record(ctx, task.ID, user, entities.EventKind("bogus"), "", "todo")
			return err
		})
		if err == nil {
			t.Fatal("expected the CHECK violation to surface")
		}
		if n := count(t, pool, "tasks"); n != 0 {
			t.Fatalf("%d tasks survived the failed transaction", n)
		}
	})

	t.Run("callback fails after both writes succeeded", func(t *testing.T) {
		boom := errors.New("boom")
		err := uow.Do(ctx, func(ctx context.Context, r interfaces.Repositories) error {
			task, err := r.Tasks.Create(ctx, project, user, "x")
			if err != nil {
				return err
			}
			if _, err := r.Events.Record(ctx, task.ID, user, entities.EventCreated, "", "todo"); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("want boom, got %v", err)
		}
		if count(t, pool, "tasks") != 0 || count(t, pool, "task_events") != 0 {
			t.Fatalf("rows survived: %d tasks, %d events", count(t, pool, "tasks"), count(t, pool, "task_events"))
		}
	})

	t.Run("callback panics", func(t *testing.T) {
		func() {
			defer func() { _ = recover() }()
			_ = uow.Do(ctx, func(ctx context.Context, r interfaces.Repositories) error {
				if _, err := r.Tasks.Create(ctx, project, user, "x"); err != nil {
					return err
				}
				panic("boom")
			})
		}()
		if n := count(t, pool, "tasks"); n != 0 {
			t.Fatalf("%d tasks survived a panic", n)
		}
	})
}

func TestEventRepository(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	user, project := seed(t, pool)
	repo := repositories.NewTaskRepository(pool)
	events := repositories.NewEventRepository(pool)

	task, err := repo.Create(ctx, project, user, "x")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := events.Record(ctx, task.ID, user, entities.EventCreated, "", "todo"); err != nil {
		t.Fatal(err)
	}
	if _, err := events.Record(ctx, task.ID, user, entities.EventStatusChanged, "todo", "done"); err != nil {
		t.Fatal(err)
	}
	if _, err := events.Record(ctx, task.ID+100, user, entities.EventCreated, "", "x"); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("unknown task: want ErrNotFound, got %v", err)
	}
	if _, err := events.Record(ctx, task.ID, user+100, entities.EventCreated, "", "x"); !errors.Is(err, exceptions.ErrActorNotFound) {
		t.Fatalf("unknown actor: want ErrActorNotFound, got %v", err)
	}

	got, err := events.List(ctx, task.ID)
	if err != nil || len(got) != 2 || got[0].Kind != entities.EventCreated || got[1].To != "done" || *got[0].ActorID != user {
		t.Fatalf("list: %+v, %v", got, err)
	}

	// Deleting the actor keeps the history but forgets who did it.
	var actor int64
	if err := pool.QueryRow(ctx, "INSERT INTO users (name, email) VALUES ('actor', 'actor@example.com') RETURNING id").Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if _, err := events.Record(ctx, task.ID, actor, entities.EventAssigned, "1", "2"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", actor); err != nil {
		t.Fatal(err)
	}
	got, err = events.List(ctx, task.ID)
	if err != nil || len(got) != 3 || got[2].ActorID != nil {
		t.Fatalf("after deleting the actor: %+v, %v", got, err)
	}

	// Events go away with their task.
	if _, err := pool.Exec(ctx, "DELETE FROM tasks WHERE id = $1", task.ID); err != nil {
		t.Fatal(err)
	}
	if n := count(t, pool, "task_events"); n != 0 {
		t.Fatalf("events must be deleted with their task, %d left", n)
	}
}

func TestGetForUpdateAndListByAssignee(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	user, project := seed(t, pool)
	repo := repositories.NewTaskRepository(pool)
	for _, title := range []string{"a", "b"} {
		if _, err := repo.Create(ctx, project, user, title); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := repo.GetForUpdate(ctx, 999); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	tasks, err := repo.ListByAssigneeForUpdate(ctx, project, user)
	if err != nil || len(tasks) != 2 || tasks[0].Title != "a" {
		t.Fatalf("got %+v, %v", tasks, err)
	}
	if none, err := repo.ListByAssigneeForUpdate(ctx, project, user+1); err != nil || len(none) != 0 {
		t.Fatalf("other user: %+v, %v", none, err)
	}
}
