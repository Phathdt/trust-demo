package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"trust-demo/modules/auth/application/dto"
	"trust-demo/modules/auth/domain/exceptions"
	"trust-demo/modules/auth/domain/interfaces"
)

// userIDKey is the fiber Locals key under which RequireAuth stores the caller's user id.
const userIDKey = "user_id"

type AuthHandler struct {
	svc interfaces.AuthService
}

func NewAuthHandler(svc interfaces.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

// RegisterPublic mounts the endpoints that must work without a token.
func (h *AuthHandler) RegisterPublic(app *fiber.App) {
	g := app.Group("/auth")
	g.Post("/register", h.register)
	g.Post("/login", h.login)
}

// RegisterProtected mounts the endpoints that need a token; call it after RequireAuth.
func (h *AuthHandler) RegisterProtected(app *fiber.App) {
	app.Get("/auth/me", h.me)
}

// RequireAuth rejects requests without a valid "Authorization: Bearer <token>" header and
// stores the authenticated user id for the handlers behind it. Routes registered before this
// middleware stay public; routes registered after it are protected.
func (h *AuthHandler) RequireAuth() fiber.Handler {
	return func(c fiber.Ctx) error {
		scheme, token, ok := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
			return exceptions.ErrUnauthorized
		}
		id, err := h.svc.Authenticate(strings.TrimSpace(token))
		if err != nil {
			return err
		}
		c.Locals(userIDKey, id)
		return c.Next()
	}
}

// actorID returns the id RequireAuth stored for the caller; writes record it as the actor.
func actorID(c fiber.Ctx) (int64, error) {
	id, ok := c.Locals(userIDKey).(int64)
	if !ok {
		return 0, exceptions.ErrUnauthorized
	}
	return id, nil
}

func (h *AuthHandler) register(c fiber.Ctx) error {
	var in dto.RegisterRequest
	if err := c.Bind().JSON(&in); err != nil {
		return bindError(err)
	}
	out, err := h.svc.Register(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}

func (h *AuthHandler) login(c fiber.Ctx) error {
	var in dto.LoginRequest
	if err := c.Bind().JSON(&in); err != nil {
		return bindError(err)
	}
	out, err := h.svc.Login(c.Context(), in)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *AuthHandler) me(c fiber.Ctx) error {
	id, ok := c.Locals(userIDKey).(int64)
	if !ok {
		return exceptions.ErrUnauthorized
	}
	out, err := h.svc.Me(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(out)
}
