package cmd

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"

	"trust-demo/cmd/handlers"
	authservices "trust-demo/modules/auth/application/services"
	authjwt "trust-demo/modules/auth/infrastructure/jwt"
	authpassword "trust-demo/modules/auth/infrastructure/password"
	authrepos "trust-demo/modules/auth/infrastructure/repositories"
	commentservices "trust-demo/modules/comment/application/services"
	commentrepos "trust-demo/modules/comment/infrastructure/repositories"
	projectservices "trust-demo/modules/project/application/services"
	projectrepos "trust-demo/modules/project/infrastructure/repositories"
	taskservices "trust-demo/modules/task/application/services"
	taskrepos "trust-demo/modules/task/infrastructure/repositories"
	userservices "trust-demo/modules/user/application/services"
	userrepos "trust-demo/modules/user/infrastructure/repositories"
)

// AuthConfig holds the settings of the access tokens issued by the auth module.
type AuthConfig struct {
	Secret []byte
	TTL    time.Duration
}

// NewApp wires every module to its HTTP handlers. The serve command and the e2e tests both
// build the app here, so tests exercise the real wiring rather than a copy of it.
//
// Only /healthz, /auth/register and /auth/login are public. Every route registered after
// RequireAuth needs a valid bearer token, so a new module is protected by default.
func NewApp(pool *pgxpool.Pool, cfg AuthConfig) (*fiber.App, error) {
	tokens, err := authjwt.NewTokenIssuer(cfg.Secret, cfg.TTL)
	if err != nil {
		return nil, err
	}
	authSvc, err := authservices.NewAuthService(authrepos.NewAccountRepository(pool), authpassword.NewBcryptHasher(bcryptCost), tokens)
	if err != nil {
		return nil, err
	}
	auth := handlers.NewAuthHandler(authSvc)

	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler, StructValidator: handlers.NewValidator()})
	app.Get("/healthz", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	auth.RegisterPublic(app)

	app.Use(auth.RequireAuth())
	auth.RegisterProtected(app)
	handlers.NewUserHandler(userservices.NewUserService(userrepos.NewUserRepository(pool))).Register(app)
	handlers.NewProjectHandler(projectservices.NewProjectService(projectrepos.NewProjectRepository(pool), projectrepos.NewUnitOfWork(pool))).Register(app)
	handlers.NewTaskHandler(taskservices.NewTaskService(taskrepos.NewTaskRepository(pool), taskrepos.NewEventRepository(pool), taskrepos.NewUnitOfWork(pool))).Register(app)
	handlers.NewCommentHandler(commentservices.NewCommentService(commentrepos.NewCommentRepository(pool))).Register(app)
	return app, nil
}

// bcryptCost is bcrypt's default work factor.
const bcryptCost = 10
