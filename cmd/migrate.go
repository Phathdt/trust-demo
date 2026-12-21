package cmd

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/urfave/cli/v3"

	"trust-demo/migrations"
)

func migrateCmd() *cli.Command {
	return &cli.Command{
		Name:  "migrate",
		Usage: "manage database migrations with goose",
		Flags: []cli.Flag{dbFlag},
		Commands: []*cli.Command{
			{Name: "up", Usage: "apply all pending migrations", Action: withProvider(migrateUp)},
			{Name: "down", Usage: "roll back the latest migration", Action: withProvider(migrateDown)},
			{Name: "status", Usage: "show migration status", Action: withProvider(migrateStatus)},
		},
	}
}

// withProvider opens the pool, wraps it for goose, and hands the provider to fn.
func withProvider(fn func(context.Context, *goose.Provider) error) cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		pool, err := connect(ctx, cmd)
		if err != nil {
			return err
		}
		defer pool.Close()
		db := stdlib.OpenDBFromPool(pool)
		p, err := migrations.NewProvider(db)
		if err != nil {
			return fmt.Errorf("goose provider: %w", err)
		}
		return fn(ctx, p)
	}
}

func migrateUp(ctx context.Context, p *goose.Provider) error {
	res, err := p.Up(ctx)
	if err != nil {
		return err
	}
	for _, r := range res {
		fmt.Println("applied", r.Source.Path)
	}
	if len(res) == 0 {
		fmt.Println("no pending migrations")
	}
	return nil
}

func migrateDown(ctx context.Context, p *goose.Provider) error {
	r, err := p.Down(ctx)
	if err != nil {
		return err
	}
	fmt.Println("rolled back", r.Source.Path)
	return nil
}

func migrateStatus(ctx context.Context, p *goose.Provider) error {
	rs, err := p.Status(ctx)
	if err != nil {
		return err
	}
	for _, r := range rs {
		fmt.Printf("%-8s %s\n", r.State, r.Source.Path)
	}
	return nil
}
