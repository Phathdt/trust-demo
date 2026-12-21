// Package repositories adapts sqlc-generated queries to the user repository port.
package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"trust-demo/modules/user/domain/entities"
	"trust-demo/modules/user/domain/exceptions"
	"trust-demo/modules/user/domain/interfaces"
	"trust-demo/modules/user/infrastructure/query/gen"
)

// Postgres SQLSTATE codes this repository translates into domain errors.
const (
	foreignKeyViolation = "23503"
	uniqueViolation     = "23505"
)

type userRepository struct {
	q *gen.Queries
}

func NewUserRepository(db gen.DBTX) interfaces.UserRepository {
	return &userRepository{q: gen.New(db)}
}

func toEntity(u *gen.User) entities.User {
	if u == nil {
		return entities.User{}
	}
	return entities.User{ID: u.ID, Name: u.Name, Email: u.Email, CreatedAt: u.CreatedAt.Time}
}

func mapErr(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return exceptions.ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == uniqueViolation:
		return exceptions.ErrEmailTaken
	case errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation:
		return exceptions.ErrUserInUse
	}
	return err
}

func (r *userRepository) Create(ctx context.Context, name, email string) (entities.User, error) {
	u, err := r.q.CreateUser(ctx, gen.CreateUserParams{Name: name, Email: email})
	return toEntity(u), mapErr(err)
}

func (r *userRepository) Get(ctx context.Context, id int64) (entities.User, error) {
	u, err := r.q.GetUser(ctx, id)
	return toEntity(u), mapErr(err)
}

func (r *userRepository) List(ctx context.Context) ([]entities.User, error) {
	rows, err := r.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]entities.User, 0, len(rows))
	for _, u := range rows {
		out = append(out, toEntity(u))
	}
	return out, nil
}

func (r *userRepository) Update(ctx context.Context, id int64, name, email string) (entities.User, error) {
	u, err := r.q.UpdateUser(ctx, gen.UpdateUserParams{ID: id, Name: name, Email: email})
	return toEntity(u), mapErr(err)
}

func (r *userRepository) Delete(ctx context.Context, id int64) error {
	n, err := r.q.DeleteUser(ctx, id)
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return exceptions.ErrNotFound
	}
	return nil
}
