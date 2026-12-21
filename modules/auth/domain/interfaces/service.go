package interfaces

import (
	"context"

	"trust-demo/modules/auth/application/dto"
)

// AuthService is consumed by the HTTP handlers and the auth middleware (cmd/handlers).
type AuthService interface {
	Register(ctx context.Context, in dto.RegisterRequest) (dto.TokenResponse, error)
	Login(ctx context.Context, in dto.LoginRequest) (dto.TokenResponse, error)
	// Authenticate validates an access token and returns the id of the user it belongs to.
	Authenticate(token string) (int64, error)
	Me(ctx context.Context, userID int64) (dto.AccountResponse, error)
}
