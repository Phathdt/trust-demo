// Package handlers exposes module use cases over HTTP with Fiber.
package handlers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"

	projecterrors "trust-demo/modules/project/domain/exceptions"
	taskerrors "trust-demo/modules/task/domain/exceptions"
)

// ErrorHandler maps domain errors to HTTP status codes in one place.
func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var fe *fiber.Error
	switch {
	case errors.Is(err, taskerrors.ErrNotFound), errors.Is(err, projecterrors.ErrNotFound):
		code = fiber.StatusNotFound
	case errors.Is(err, taskerrors.ErrInvalidTitle),
		errors.Is(err, taskerrors.ErrInvalidStatus),
		errors.Is(err, taskerrors.ErrInvalidProject),
		errors.Is(err, taskerrors.ErrProjectNotFound),
		errors.Is(err, projecterrors.ErrInvalidName):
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
