package handlers

import (
	"github.com/gofiber/fiber/v3"

	"trust-demo/modules/comment/application/dto"
	"trust-demo/modules/comment/domain/interfaces"
)

type CommentHandler struct {
	svc interfaces.CommentService
}

func NewCommentHandler(svc interfaces.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

func (h *CommentHandler) Register(app *fiber.App) {
	app.Post("/tasks/:id/comments", h.create)
	app.Get("/tasks/:id/comments", h.listByTask)
	app.Get("/comments/:id", h.get)
	app.Patch("/comments/:id", h.update)
	app.Delete("/comments/:id", h.delete)
}

func (h *CommentHandler) create(c fiber.Ctx) error {
	taskID, err := parseID(c)
	if err != nil {
		return err
	}
	var in dto.CreateCommentRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.Create(c.Context(), taskID, in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}

func (h *CommentHandler) listByTask(c fiber.Ctx) error {
	taskID, err := parseID(c)
	if err != nil {
		return err
	}
	out, err := h.svc.ListByTask(c.Context(), taskID)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *CommentHandler) get(c fiber.Ctx) error {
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

func (h *CommentHandler) update(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var in dto.UpdateCommentRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.Update(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *CommentHandler) delete(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	if err := h.svc.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
