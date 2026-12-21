package handlers

import (
	"github.com/gofiber/fiber/v3"

	"trust-demo/modules/project/application/dto"
	"trust-demo/modules/project/domain/interfaces"
)

type ProjectHandler struct {
	svc interfaces.ProjectService
}

func NewProjectHandler(svc interfaces.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

func (h *ProjectHandler) Register(app *fiber.App) {
	g := app.Group("/projects")
	g.Post("/", h.create)
	g.Get("/", h.list)
	g.Get("/:id", h.get)
	g.Put("/:id", h.update)
	g.Delete("/:id", h.delete)
	g.Post("/:id/members", h.addMember)
	g.Get("/:id/members", h.listMembers)
	g.Delete("/:id/members/:user_id", h.removeMember)
}

func (h *ProjectHandler) create(c fiber.Ctx) error {
	var in dto.CreateProjectRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.Create(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}

func (h *ProjectHandler) list(c fiber.Ctx) error {
	out, err := h.svc.List(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *ProjectHandler) get(c fiber.Ctx) error {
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

func (h *ProjectHandler) update(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var in dto.UpdateProjectRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.Update(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *ProjectHandler) delete(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	if err := h.svc.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *ProjectHandler) addMember(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var in dto.AddMemberRequest
	if err := c.Bind().JSON(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	out, err := h.svc.AddMember(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}

func (h *ProjectHandler) listMembers(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	out, err := h.svc.ListMembers(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (h *ProjectHandler) removeMember(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	userID, err := parseIDParam(c, "user_id")
	if err != nil {
		return err
	}
	if err := h.svc.RemoveMember(c.Context(), id, userID); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
