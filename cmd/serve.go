package cmd

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/urfave/cli/v3"

	"trust-demo/cmd/handlers"
	projectservices "trust-demo/modules/project/application/services"
	projectrepos "trust-demo/modules/project/infrastructure/repositories"
	taskservices "trust-demo/modules/task/application/services"
	taskrepos "trust-demo/modules/task/infrastructure/repositories"
	userservices "trust-demo/modules/user/application/services"
	userrepos "trust-demo/modules/user/infrastructure/repositories"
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
	app.Get("/healthz", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	handlers.NewProjectHandler(projectservices.NewProjectService(projectrepos.NewProjectRepository(pool))).Register(app)
	handlers.NewUserHandler(userservices.NewUserService(userrepos.NewUserRepository(pool))).Register(app)
	handlers.NewTaskHandler(taskservices.NewTaskService(taskrepos.NewTaskRepository(pool))).Register(app)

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
