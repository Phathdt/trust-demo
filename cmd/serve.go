package cmd

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/urfave/cli/v3"

	"trust-demo/cmd/handlers"
	"trust-demo/modules/task/application/services"
	"trust-demo/modules/task/infrastructure/repositories"
)

func serveCmd() *cli.Command {
	return &cli.Command{
		Name:  "serve",
		Usage: "start the HTTP server",
		Flags: []cli.Flag{
			dbFlag,
			&cli.StringFlag{Name: "addr", Value: ":3000", Sources: cli.EnvVars("ADDR")},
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

	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler})
	handlers.NewHandler(services.NewTaskService(repositories.NewTaskRepository(pool))).Register(app)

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
