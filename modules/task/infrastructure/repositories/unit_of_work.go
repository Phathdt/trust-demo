package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"

	"trust-demo/modules/task/domain/interfaces"
)

// txStarter is satisfied by *pgxpool.Pool.
type txStarter interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type unitOfWork struct {
	db txStarter
}

func NewUnitOfWork(db txStarter) interfaces.UnitOfWork { return &unitOfWork{db: db} }

// Do binds every repository to one pgx transaction. pgx.BeginFunc commits when fn returns nil and
// rolls back when it returns an error or panics.
func (u *unitOfWork) Do(ctx context.Context, fn func(ctx context.Context, r interfaces.Repositories) error) error {
	return pgx.BeginFunc(ctx, u.db, func(tx pgx.Tx) error {
		return fn(ctx, interfaces.Repositories{Tasks: NewTaskRepository(tx), Events: NewEventRepository(tx)})
	})
}
