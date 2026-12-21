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

// ReassignRequest moves all of FromUserID's tasks in a project to ToUserID.
type ReassignRequest struct {
	ProjectID  int64 `json:"project_id" validate:"gt=0"`
	FromUserID int64 `json:"from_user_id" validate:"gt=0"`
	ToUserID   int64 `json:"to_user_id" validate:"gt=0"`
}

type ReassignResponse struct {
	Reassigned int            `json:"reassigned"`
	Tasks      []TaskResponse `json:"tasks"`
}

type EventResponse struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	ActorID   *int64    `json:"actor_id"`
	Kind      string    `json:"kind"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	CreatedAt time.Time `json:"created_at"`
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

func EventFromEntity(e entities.Event) EventResponse {
	return EventResponse{ID: e.ID, TaskID: e.TaskID, ActorID: e.ActorID, Kind: string(e.Kind), From: e.From, To: e.To, CreatedAt: e.CreatedAt}
}
