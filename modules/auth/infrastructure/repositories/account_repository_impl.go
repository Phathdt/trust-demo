// Package repositories adapts sqlc-generated queries to the account repository port.
package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"trust-demo/modules/auth/domain/entities"
	"trust-demo/modules/auth/domain/exceptions"
	"trust-demo/modules/auth/domain/interfaces"
	"trust-demo/modules/auth/infrastructure/query/gen"
)

// uniqueViolation is the Postgres SQLSTATE this repository translates into a domain error.
const uniqueViolation = "23505"

type accountRepository struct {
	q *gen.Queries
}

func NewAccountRepository(db gen.DBTX) interfaces.AccountRepository {
	return &accountRepository{q: gen.New(db)}
}

// mapErr hides whether a row is missing: an unknown email and a user without credentials both
// look like bad credentials to the caller.
func mapErr(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return exceptions.ErrInvalidCredentials
	case errors.As(err, &pgErr) && pgErr.Code == uniqueViolation:
		return exceptions.ErrEmailTaken
	}
	return err
}

func (r *accountRepository) Register(ctx context.Context, name, email, passwordHash string) (entities.Account, error) {
	row, err := r.q.RegisterAccount(ctx, gen.RegisterAccountParams{Name: name, Email: email, PasswordHash: passwordHash})
	if err != nil {
		return entities.Account{}, mapErr(err)
	}
	return entities.Account{ID: row.ID, Name: row.Name, Email: row.Email, PasswordHash: passwordHash, CreatedAt: row.CreatedAt}, nil
}

func (r *accountRepository) GetByEmail(ctx context.Context, email string) (entities.Account, error) {
	row, err := r.q.GetAccountByEmail(ctx, email)
	if err != nil {
		return entities.Account{}, mapErr(err)
	}
	return entities.Account{ID: row.ID, Name: row.Name, Email: row.Email, PasswordHash: row.PasswordHash, CreatedAt: row.CreatedAt}, nil
}

func (r *accountRepository) Get(ctx context.Context, id int64) (entities.Account, error) {
	row, err := r.q.GetAccount(ctx, id)
	if err != nil {
		return entities.Account{}, mapErr(err)
	}
	return entities.Account{ID: row.ID, Name: row.Name, Email: row.Email, PasswordHash: row.PasswordHash, CreatedAt: row.CreatedAt}, nil
}
