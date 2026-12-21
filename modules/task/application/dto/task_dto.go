// Package dto contains the request and response shapes used across the API boundary.
package dto

import (
	"time"

	"trust-demo/modules/task/domain/entities"
)

type CreateTaskRequest struct {
	ProjectID  int64  `json:"project_id" validate:"gt=0"`
	AssigneeID int64  `json:"assignee_id" validate:"gt=0"`
	Title      string `json:"title" validate:"required,max=200"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=todo doing done"`
}

type UpdateAssigneeRequest struct {
	AssigneeID int64 `json:"assignee_id" validate:"gt=0"`
}

type TaskResponse struct {
	ID         int64     `json:"id"`
	ProjectID  int64     `json:"project_id"`
	AssigneeID int64     `json:"assignee_id"`
	Title      string    `json:"title"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

func FromEntity(t entities.Task) TaskResponse {
	return TaskResponse{ID: t.ID, ProjectID: t.ProjectID, AssigneeID: t.AssigneeID, Title: t.Title, Status: string(t.Status), CreatedAt: t.CreatedAt}
}
