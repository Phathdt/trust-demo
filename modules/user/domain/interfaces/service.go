// Package interfaces declares the ports between layers.
package interfaces

import (
	"context"

	"trust-demo/modules/user/application/dto"
)

// UserService is consumed by the HTTP handlers (cmd/handlers).
type UserService interface {
	Create(ctx context.Context, in dto.CreateUserRequest) (dto.UserResponse, error)
	Get(ctx context.Context, id int64) (dto.UserResponse, error)
	List(ctx context.Context) ([]dto.UserResponse, error)
	Update(ctx context.Context, id int64, in dto.UpdateUserRequest) (dto.UserResponse, error)
	Delete(ctx context.Context, id int64) error
}
