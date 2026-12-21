package cmd

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"

	"trust-demo/cmd/handlers"
	commentservices "trust-demo/modules/comment/application/services"
	commentrepos "trust-demo/modules/comment/infrastructure/repositories"
	projectservices "trust-demo/modules/project/application/services"
	projectrepos "trust-demo/modules/project/infrastructure/repositories"
	taskservices "trust-demo/modules/task/application/services"
	taskrepos "trust-demo/modules/task/infrastructure/repositories"
	userservices "trust-demo/modules/user/application/services"
	userrepos "trust-demo/modules/user/infrastructure/repositories"
)

// NewApp wires every module to its HTTP handlers. The serve command and the e2e tests both
// build the app here, so tests exercise the real wiring rather than a copy of it.
func NewApp(pool *pgxpool.Pool) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler})
	app.Get("/healthz", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	handlers.NewUserHandler(userservices.NewUserService(userrepos.NewUserRepository(pool))).Register(app)
	handlers.NewProjectHandler(projectservices.NewProjectService(projectrepos.NewProjectRepository(pool))).Register(app)
	handlers.NewTaskHandler(taskservices.NewTaskService(taskrepos.NewTaskRepository(pool))).Register(app)
	handlers.NewCommentHandler(commentservices.NewCommentService(commentrepos.NewCommentRepository(pool))).Register(app)
	return app
}
