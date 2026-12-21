package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"

	"trust-demo/modules/project/domain/interfaces"
)

// txStarter is satisfied by *pgxpool.Pool.
type txStarter interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type unitOfWork struct {
	db txStarter
}

func NewUnitOfWork(db txStarter) interfaces.UnitOfWork { return &unitOfWork{db: db} }

// Do binds the repository to one pgx transaction. pgx.BeginFunc commits when fn returns nil and
// rolls back when it returns an error or panics.
func (u *unitOfWork) Do(ctx context.Context, fn func(ctx context.Context, repo interfaces.ProjectRepository) error) error {
	return pgx.BeginFunc(ctx, u.db, func(tx pgx.Tx) error {
		return fn(ctx, NewProjectRepository(tx))
	})
}
