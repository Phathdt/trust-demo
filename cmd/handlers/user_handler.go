package handlers

import (
	"github.com/gofiber/fiber/v3"

	"trust-demo/modules/user/application/dto"
	"trust-demo/modules/user/domain/interfaces"
)

type UserHandler struct {
	svc interfaces.UserService
}

func NewUserHandler(svc interfaces.UserService) *UserHandler { return &UserHandler{svc: svc} }

func (h *UserHandler) Register(app *fiber.App) {
	g := app.Group("/users")
	g.Post("/", h.create)
	g.Get("/", h.list)
	g.Get("/:id", h.get)
	g.Put("/:id", h.update)
	g.Delete("/:id", h.delete)
}

func (h *UserHandler) create(c fiber.Ctx) error {
	var in dto.CreateUserRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.Create(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}

func (h *UserHandler) list(c fiber.Ctx) error {
	out, err := h.svc.List(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *UserHandler) get(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	out, err := h.svc.Get(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *UserHandler) update(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var in dto.UpdateUserRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.Update(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *UserHandler) delete(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	if err := h.svc.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
