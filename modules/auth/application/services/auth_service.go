// Package services implements auth use cases on top of the repository, hasher and token ports.
package services

import (
	"context"
	"errors"

	"trust-demo/modules/auth/application/dto"
	"trust-demo/modules/auth/domain/entities"
	"trust-demo/modules/auth/domain/exceptions"
	"trust-demo/modules/auth/domain/interfaces"
)

type authService struct {
	repo   interfaces.AccountRepository
	hasher interfaces.PasswordHasher
	tokens interfaces.TokenIssuer
	// dummyHash is verified when the email is unknown so a miss costs as much as a wrong password.
	dummyHash string
}

func NewAuthService(repo interfaces.AccountRepository, hasher interfaces.PasswordHasher, tokens interfaces.TokenIssuer) (interfaces.AuthService, error) {
	dummy, err := hasher.Hash("not-a-real-password")
	if err != nil {
		return nil, err
	}
	return &authService{repo: repo, hasher: hasher, tokens: tokens, dummyHash: dummy}, nil
}

func (s *authService) tokenFor(a entities.Account) (dto.TokenResponse, error) {
	token, exp, err := s.tokens.Issue(a.ID)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	return dto.TokenResponse{AccessToken: token, TokenType: "Bearer", ExpiresAt: exp, User: dto.FromEntity(a)}, nil
}

func (s *authService) Register(ctx context.Context, in dto.RegisterRequest) (dto.TokenResponse, error) {
	name, err := entities.NormalizeName(in.Name)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	email, err := entities.NormalizeEmail(in.Email)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if err := entities.ValidatePassword(in.Password); err != nil {
		return dto.TokenResponse{}, err
	}
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	a, err := s.repo.Register(ctx, name, email, hash)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	return s.tokenFor(a)
}

// Login answers every failure with the same error so callers cannot tell which emails exist.
func (s *authService) Login(ctx context.Context, in dto.LoginRequest) (dto.TokenResponse, error) {
	email, err := entities.NormalizeEmail(in.Email)
	if err != nil {
		return dto.TokenResponse{}, exceptions.ErrInvalidCredentials
	}
	a, err := s.repo.GetByEmail(ctx, email)
	if errors.Is(err, exceptions.ErrInvalidCredentials) {
		s.hasher.Verify(s.dummyHash, in.Password)
		return dto.TokenResponse{}, exceptions.ErrInvalidCredentials
	}
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if !s.hasher.Verify(a.PasswordHash, in.Password) {
		return dto.TokenResponse{}, exceptions.ErrInvalidCredentials
	}
	return s.tokenFor(a)
}

func (s *authService) Authenticate(token string) (int64, error) {
	id, err := s.tokens.Parse(token)
	if err != nil {
		return 0, exceptions.ErrUnauthorized
	}
	return id, nil
}

func (s *authService) Me(ctx context.Context, userID int64) (dto.AccountResponse, error) {
	a, err := s.repo.Get(ctx, userID)
	if err != nil {
		return dto.AccountResponse{}, err
	}
	return dto.FromEntity(a), nil
}
