// Package interfaces declares the ports between layers.
package interfaces

import (
	"context"

	"trust-demo/modules/task/application/dto"
)

// TaskService is consumed by the HTTP handlers (cmd/handlers).
type TaskService interface {
	Create(ctx context.Context, in dto.CreateTaskRequest) (dto.TaskResponse, error)
	Get(ctx context.Context, id int64) (dto.TaskResponse, error)
	List(ctx context.Context, projectID *int64) ([]dto.TaskResponse, error)
	UpdateStatus(ctx context.Context, id int64, in dto.UpdateStatusRequest) (dto.TaskResponse, error)
	UpdateAssignee(ctx context.Context, id int64, in dto.UpdateAssigneeRequest) (dto.TaskResponse, error)
	Delete(ctx context.Context, id int64) error
}
