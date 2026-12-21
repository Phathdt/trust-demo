package cmd

import (
	"context"
	"errors"
	"time"

	"github.com/urfave/cli/v3"
)

func serveCmd() *cli.Command {
	return &cli.Command{
		Name:  "serve",
		Usage: "start the HTTP server",
		Flags: []cli.Flag{
			dbFlag,
			&cli.StringFlag{Name: "addr", Value: ":3000", Sources: cli.EnvVars("ADDR")},
			&cli.StringFlag{Name: "jwt-secret", Usage: "HMAC key for access tokens (at least 32 bytes)", Required: true, Sources: cli.EnvVars("JWT_SECRET")},
			&cli.DurationFlag{Name: "jwt-ttl", Value: time.Hour, Usage: "access token lifetime", Sources: cli.EnvVars("JWT_TTL")},
		},
		Action: serveAction,
	}
}

func serveAction(ctx context.Context, cmd *cli.Command) error {
	pool, err := connect(ctx, cmd)
	if err != nil {
		return err
	}
	defer pool.Close()

	app, err := NewApp(pool, AuthConfig{Secret: []byte(cmd.String("jwt-secret")), TTL: cmd.Duration("jwt-ttl")})
	if err != nil {
		return err
	}

	errCh := make(chan error, 1)
	go func() { errCh <- app.Listen(cmd.String("addr")) }()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := app.ShutdownWithContext(sctx); err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
		return nil
	}
}
