//go:build integration

package repositories_test

import (
	"context"
	"errors"
	"testing"

	"trust-demo/internal/testdb"
	"trust-demo/modules/project/domain/exceptions"
	"trust-demo/modules/project/domain/interfaces"
	"trust-demo/modules/project/infrastructure/repositories"
)

func TestUnitOfWorkCreatesProjectWithMembers(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	var u1, u2 int64
	for i, dst := range []*int64{&u1, &u2} {
		if err := pool.QueryRow(ctx, "INSERT INTO users (name, email) VALUES ('u', $1) RETURNING id", []string{"a@example.com", "b@example.com"}[i]).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	uow := repositories.NewUnitOfWork(pool)

	var projectID int64
	err := uow.Do(ctx, func(ctx context.Context, repo interfaces.ProjectRepository) error {
		p, err := repo.Create(ctx, "p", "")
		if err != nil {
			return err
		}
		projectID = p.ID
		for _, u := range []int64{u1, u2} {
			if _, err := repo.AddMember(ctx, p.ID, u); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	members, err := repositories.NewProjectRepository(pool).ListMembers(ctx, projectID)
	if err != nil || len(members) != 2 {
		t.Fatalf("members: %+v, %v", members, err)
	}
}

// An unknown user midway must take the project and the members added before it down too.
func TestUnitOfWorkRollsBackProjectWhenAMemberFails(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	var u1 int64
	if err := pool.QueryRow(ctx, "INSERT INTO users (name, email) VALUES ('u', 'a@example.com') RETURNING id").Scan(&u1); err != nil {
		t.Fatal(err)
	}

	err := repositories.NewUnitOfWork(pool).Do(ctx, func(ctx context.Context, repo interfaces.ProjectRepository) error {
		p, err := repo.Create(ctx, "p", "")
		if err != nil {
			return err
		}
		if _, err := repo.AddMember(ctx, p.ID, u1); err != nil {
			return err
		}
		_, err = repo.AddMember(ctx, p.ID, u1+1000)
		return err
	})
	if !errors.Is(err, exceptions.ErrUserNotFound) {
		t.Fatalf("want ErrUserNotFound, got %v", err)
	}
	var projects, members int
	if err := pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM projects), (SELECT count(*) FROM project_members)").Scan(&projects, &members); err != nil {
		t.Fatal(err)
	}
	if projects != 0 || members != 0 {
		t.Fatalf("%d projects and %d members survived the rollback", projects, members)
	}
}
