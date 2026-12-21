// Package testdb starts a throwaway Postgres in Docker, migrated to the latest schema,
// for integration and e2e tests. It needs a running Docker daemon.
package testdb

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"trust-demo/migrations"
)

const image = "postgres:17-alpine"

// Start launches Postgres, applies every migration and returns a pool plus a stop function
// that closes the pool and terminates the container. Use it from TestMain; tests should use New.
func Start(ctx context.Context) (*pgxpool.Pool, func(), error) {
	ctr, err := postgres.Run(ctx, image,
		postgres.WithDatabase("trust_demo"),
		postgres.WithUsername("demo"),
		postgres.WithPassword("demo"),
		postgres.BasicWaitStrategies(),
	)
	terminate := func() { _ = testcontainers.TerminateContainer(ctr) } // safe on a nil container
	if err != nil {
		terminate()
		return nil, nil, fmt.Errorf("start postgres container (is Docker running?): %w", err)
	}
	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		terminate()
		return nil, nil, fmt.Errorf("connection string: %w", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		terminate()
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	stop := func() {
		pool.Close()
		terminate()
	}
	p, err := migrations.NewProvider(stdlib.OpenDBFromPool(pool))
	if err != nil {
		stop()
		return nil, nil, fmt.Errorf("goose provider: %w", err)
	}
	if _, err := p.Up(ctx); err != nil {
		stop()
		return nil, nil, fmt.Errorf("migrate: %w", err)
	}
	return pool, stop, nil
}

// New returns a pool on a fresh, migrated database that lives for the duration of the test.
// Because every test gets its own database, tests never need to clean up rows.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, stop, err := Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return pool
}
