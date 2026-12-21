// Package cmd wires the urfave/cli command tree.
package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/urfave/cli/v3"
)

const defaultDB = "postgres://demo:demo@localhost:5439/trust_demo?sslmode=disable"

var dbFlag = &cli.StringFlag{
	Name:    "database-url",
	Value:   defaultDB,
	Sources: cli.EnvVars("DATABASE_URL"),
	Usage:   "Postgres connection string",
}

// Execute loads the optional .env file and runs the root command.
func Execute() error {
	// .env is optional; real environment variables always win over it.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return newRoot().Run(ctx, os.Args)
}

func newRoot() *cli.Command {
	return &cli.Command{
		Name:     "trust-demo",
		Usage:    "inverted pyramid demo: Fiber + sqlc + Postgres",
		Commands: []*cli.Command{migrateCmd(), serveCmd(), verifyCmd()},
	}
}

func connect(ctx context.Context, cmd *cli.Command) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cmd.String("database-url"))
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return pool, nil
}
