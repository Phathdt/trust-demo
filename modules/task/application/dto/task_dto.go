// Package dto contains the request and response shapes used across the API boundary.
package dto

import (
	"time"

	"trust-demo/modules/task/domain/entities"
)

type CreateTaskRequest struct {
	Title string `json:"title"`
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

type TaskResponse struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func FromEntity(t entities.Task) TaskResponse {
	return TaskResponse{ID: t.ID, Title: t.Title, Status: string(t.Status), CreatedAt: t.CreatedAt}
}
