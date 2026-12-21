// Package handlers exposes the task use cases over HTTP with Fiber.
package handlers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"trust-demo/modules/task/application/dto"
	"trust-demo/modules/task/domain/exceptions"
	"trust-demo/modules/task/domain/interfaces"
)

type Handler struct {
	svc interfaces.TaskService
}

func NewHandler(svc interfaces.TaskService) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(app *fiber.App) {
	app.Get("/healthz", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	g := app.Group("/tasks")
	g.Post("/", h.create)
	g.Get("/", h.list)
	g.Get("/:id", h.get)
	g.Patch("/:id/status", h.updateStatus)
	g.Delete("/:id", h.delete)
}

// ErrorHandler maps domain errors to HTTP status codes in one place.
func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var fe *fiber.Error
	switch {
	case errors.Is(err, exceptions.ErrNotFound):
		code = fiber.StatusNotFound
	case errors.Is(err, exceptions.ErrInvalidTitle), errors.Is(err, exceptions.ErrInvalidStatus):
		code = fiber.StatusUnprocessableEntity
	case errors.As(err, &fe):
		code = fe.Code
	}
	msg := err.Error()
	if code == fiber.StatusInternalServerError {
		msg = "internal error"
	}
	return c.Status(code).JSON(fiber.Map{"error": msg})
}

func parseID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	return id, nil
}

func (h *Handler) create(c fiber.Ctx) error {
	var in dto.CreateTaskRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.Create(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}

func (h *Handler) list(c fiber.Ctx) error {
	out, err := h.svc.List(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *Handler) get(c fiber.Ctx) error {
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

func (h *Handler) updateStatus(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var in dto.UpdateStatusRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.UpdateStatus(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *Handler) delete(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	if err := h.svc.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
