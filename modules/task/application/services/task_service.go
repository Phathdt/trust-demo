// Package services implements use cases on top of the repository port.
package services

import (
	"context"

	"trust-demo/modules/task/application/dto"
	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/interfaces"
)

type taskService struct {
	repo interfaces.TaskRepository
}

func NewTaskService(repo interfaces.TaskRepository) interfaces.TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) Create(ctx context.Context, in dto.CreateTaskRequest) (dto.TaskResponse, error) {
	if err := entities.ValidateProjectID(in.ProjectID); err != nil {
		return dto.TaskResponse{}, err
	}
	if err := entities.ValidateAssigneeID(in.AssigneeID); err != nil {
		return dto.TaskResponse{}, err
	}
	title, err := entities.NormalizeTitle(in.Title)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	t, err := s.repo.Create(ctx, in.ProjectID, in.AssigneeID, title)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	return dto.FromEntity(t), nil
}

func (s *taskService) Get(ctx context.Context, id int64) (dto.TaskResponse, error) {
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	return dto.FromEntity(t), nil
}

func (s *taskService) List(ctx context.Context, projectID *int64) ([]dto.TaskResponse, error) {
	ts, err := s.repo.List(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.TaskResponse, 0, len(ts))
	for _, t := range ts {
		out = append(out, dto.FromEntity(t))
	}
	return out, nil
}

func (s *taskService) UpdateStatus(ctx context.Context, id int64, in dto.UpdateStatusRequest) (dto.TaskResponse, error) {
	st, err := entities.ParseStatus(in.Status)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	t, err := s.repo.UpdateStatus(ctx, id, st)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	return dto.FromEntity(t), nil
}

func (s *taskService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *taskService) UpdateAssignee(ctx context.Context, id int64, in dto.UpdateAssigneeRequest) (dto.TaskResponse, error) {
	if err := entities.ValidateAssigneeID(in.AssigneeID); err != nil {
		return dto.TaskResponse{}, err
	}
	t, err := s.repo.UpdateAssignee(ctx, id, in.AssigneeID)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	return dto.FromEntity(t), nil
}
