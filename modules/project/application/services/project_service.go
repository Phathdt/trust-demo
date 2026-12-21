// Package services implements project use cases on top of the repository port.
package services

import (
	"context"

	"trust-demo/modules/project/application/dto"
	"trust-demo/modules/project/domain/entities"
	"trust-demo/modules/project/domain/interfaces"
)

type projectService struct {
	repo interfaces.ProjectRepository
}

func NewProjectService(repo interfaces.ProjectRepository) interfaces.ProjectService {
	return &projectService{repo: repo}
}

func (s *projectService) Create(ctx context.Context, in dto.CreateProjectRequest) (dto.ProjectResponse, error) {
	name, err := entities.NormalizeName(in.Name)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	p, err := s.repo.Create(ctx, name, in.Description)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	return dto.FromEntity(p), nil
}

func (s *projectService) Get(ctx context.Context, id int64) (dto.ProjectResponse, error) {
	p, err := s.repo.Get(ctx, id)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	return dto.FromEntity(p), nil
}

func (s *projectService) List(ctx context.Context) ([]dto.ProjectResponse, error) {
	ps, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ProjectResponse, 0, len(ps))
	for _, p := range ps {
		out = append(out, dto.FromEntity(p))
	}
	return out, nil
}

func (s *projectService) Update(ctx context.Context, id int64, in dto.UpdateProjectRequest) (dto.ProjectResponse, error) {
	name, err := entities.NormalizeName(in.Name)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	p, err := s.repo.Update(ctx, id, name, in.Description)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	return dto.FromEntity(p), nil
}

func (s *projectService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
