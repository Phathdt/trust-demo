// Package handlers exposes module use cases over HTTP with Fiber.
package handlers

import (
	"errors"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"

	autherrors "trust-demo/modules/auth/domain/exceptions"
	commenterrors "trust-demo/modules/comment/domain/exceptions"
	projecterrors "trust-demo/modules/project/domain/exceptions"
	taskerrors "trust-demo/modules/task/domain/exceptions"
	usererrors "trust-demo/modules/user/domain/exceptions"
)

// statusFor maps domain errors to HTTP status codes in one place.
func statusFor(err error) (int, bool) {
	switch {
	case errors.Is(err, autherrors.ErrInvalidCredentials),
		errors.Is(err, autherrors.ErrUnauthorized),
		errors.Is(err, taskerrors.ErrActorNotFound):
		return fiber.StatusUnauthorized, true
	case errors.Is(err, taskerrors.ErrNotFound),
		errors.Is(err, projecterrors.ErrNotFound),
		errors.Is(err, projecterrors.ErrMemberNotFound),
		errors.Is(err, usererrors.ErrNotFound),
		errors.Is(err, commenterrors.ErrNotFound),
		errors.Is(err, commenterrors.ErrTaskNotFound):
		return fiber.StatusNotFound, true
	case errors.Is(err, usererrors.ErrEmailTaken),
		errors.Is(err, autherrors.ErrEmailTaken),
		errors.Is(err, usererrors.ErrUserInUse),
		errors.Is(err, projecterrors.ErrMemberHasTasks):
		return fiber.StatusConflict, true
	case errors.Is(err, taskerrors.ErrInvalidTitle),
		errors.Is(err, taskerrors.ErrSameAssignee),
		errors.Is(err, taskerrors.ErrInvalidStatus),
		errors.Is(err, taskerrors.ErrInvalidProject),
		errors.Is(err, taskerrors.ErrProjectNotFound),
		errors.Is(err, taskerrors.ErrInvalidAssignee),
		errors.Is(err, taskerrors.ErrAssigneeNotMember),
		errors.Is(err, projecterrors.ErrInvalidName),
		errors.Is(err, projecterrors.ErrInvalidDescription),
		errors.Is(err, projecterrors.ErrInvalidUser),
		errors.Is(err, projecterrors.ErrUserNotFound),
		errors.Is(err, autherrors.ErrInvalidName),
		errors.Is(err, autherrors.ErrInvalidEmail),
		errors.Is(err, autherrors.ErrWeakPassword),
		errors.Is(err, usererrors.ErrInvalidName),
		errors.Is(err, usererrors.ErrInvalidEmail),
		errors.Is(err, commenterrors.ErrInvalidBody),
		errors.Is(err, commenterrors.ErrInvalidAuthor),
		errors.Is(err, commenterrors.ErrAuthorNotMember):
		return fiber.StatusUnprocessableEntity, true
	}
	return 0, false
}

// ErrorHandler is the Fiber error handler: domain errors keep their message, anything else is a 500.
func ErrorHandler(c fiber.Ctx, err error) error {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "validation failed", "fields": fieldErrors(verrs)})
	}
	if code, ok := statusFor(err); ok {
		return c.Status(code).JSON(fiber.Map{"error": err.Error()})
	}
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
	}
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
}

func parseIDParam(c fiber.Ctx, name string) (int64, error) {
	id, err := strconv.ParseInt(c.Params(name), 10, 64)
	if err != nil {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid "+name)
	}
	return id, nil
}

func parseID(c fiber.Ctx) (int64, error) { return parseIDParam(c, "id") }

// bindError turns a c.Bind().JSON failure into a response: a failed `validate` rule keeps its
// details (422), anything else means the body was not the JSON we expected (400).
func bindError(err error) error {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		return err
	}
	return fiber.NewError(fiber.StatusBadRequest, "invalid json")
}
