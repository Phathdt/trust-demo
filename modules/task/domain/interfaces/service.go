// Package interfaces declares the ports between layers.
package interfaces

import (
	"context"

	"trust-demo/modules/task/application/dto"
)

// TaskService is consumed by the HTTP handlers (cmd/handlers). Every write takes the acting user
// so it can be recorded in the task's event trail.
type TaskService interface {
	Create(ctx context.Context, actorID int64, in dto.CreateTaskRequest) (dto.TaskResponse, error)
	Get(ctx context.Context, id int64) (dto.TaskResponse, error)
	List(ctx context.Context, projectID *int64) ([]dto.TaskResponse, error)
	UpdateStatus(ctx context.Context, actorID, id int64, in dto.UpdateStatusRequest) (dto.TaskResponse, error)
	UpdateAssignee(ctx context.Context, actorID, id int64, in dto.UpdateAssigneeRequest) (dto.TaskResponse, error)
	// ReassignAll moves every task a user holds in a project to another member, all or nothing.
	ReassignAll(ctx context.Context, actorID int64, in dto.ReassignRequest) (dto.ReassignResponse, error)
	Events(ctx context.Context, taskID int64) ([]dto.EventResponse, error)
	Delete(ctx context.Context, id int64) error
}
