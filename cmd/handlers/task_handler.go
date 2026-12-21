package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"trust-demo/modules/task/application/dto"
	"trust-demo/modules/task/domain/interfaces"
)

type TaskHandler struct {
	svc interfaces.TaskService
}

func NewTaskHandler(svc interfaces.TaskService) *TaskHandler { return &TaskHandler{svc: svc} }

func (h *TaskHandler) Register(app *fiber.App) {
	g := app.Group("/tasks")
	g.Post("/", h.create)
	g.Get("/", h.list)
	g.Get("/:id", h.get)
	g.Patch("/:id/status", h.updateStatus)
	g.Patch("/:id/assignee", h.updateAssignee)
	g.Delete("/:id", h.delete)
}

func (h *TaskHandler) create(c fiber.Ctx) error {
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

// list supports an optional ?project_id= filter.
func (h *TaskHandler) list(c fiber.Ctx) error {
	var projectID *int64
	if raw := c.Query("project_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid project_id")
		}
		projectID = &id
	}
	out, err := h.svc.List(c.Context(), projectID)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *TaskHandler) get(c fiber.Ctx) error {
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

func (h *TaskHandler) updateStatus(c fiber.Ctx) error {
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

func (h *TaskHandler) updateAssignee(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var in dto.UpdateAssigneeRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.UpdateAssignee(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *TaskHandler) delete(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	if err := h.svc.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
