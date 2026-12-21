// Package services implements user use cases on top of the repository port.
package services

import (
	"context"

	"trust-demo/modules/user/application/dto"
	"trust-demo/modules/user/domain/entities"
	"trust-demo/modules/user/domain/interfaces"
)

type userService struct {
	repo interfaces.UserRepository
}

func NewUserService(repo interfaces.UserRepository) interfaces.UserService {
	return &userService{repo: repo}
}

// normalize validates the fields shared by create and update.
func normalize(name, email string) (string, string, error) {
	n, err := entities.NormalizeName(name)
	if err != nil {
		return "", "", err
	}
	e, err := entities.NormalizeEmail(email)
	if err != nil {
		return "", "", err
	}
	return n, e, nil
}

func (s *userService) Create(ctx context.Context, in dto.CreateUserRequest) (dto.UserResponse, error) {
	name, email, err := normalize(in.Name, in.Email)
	if err != nil {
		return dto.UserResponse{}, err
	}
	u, err := s.repo.Create(ctx, name, email)
	if err != nil {
		return dto.UserResponse{}, err
	}
	return dto.FromEntity(u), nil
}

func (s *userService) Get(ctx context.Context, id int64) (dto.UserResponse, error) {
	u, err := s.repo.Get(ctx, id)
	if err != nil {
		return dto.UserResponse{}, err
	}
	return dto.FromEntity(u), nil
}

func (s *userService) List(ctx context.Context) ([]dto.UserResponse, error) {
	us, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.UserResponse, 0, len(us))
	for _, u := range us {
		out = append(out, dto.FromEntity(u))
	}
	return out, nil
}

func (s *userService) Update(ctx context.Context, id int64, in dto.UpdateUserRequest) (dto.UserResponse, error) {
	name, email, err := normalize(in.Name, in.Email)
	if err != nil {
		return dto.UserResponse{}, err
	}
	u, err := s.repo.Update(ctx, id, name, email)
	if err != nil {
		return dto.UserResponse{}, err
	}
	return dto.FromEntity(u), nil
}

func (s *userService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
