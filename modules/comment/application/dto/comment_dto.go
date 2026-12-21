// Package dto contains the request and response shapes used across the API boundary.
package dto

import (
	"time"

	"trust-demo/modules/comment/domain/entities"
)

type CreateCommentRequest struct {
	AuthorID int64  `json:"author_id" validate:"gt=0"`
	Body     string `json:"body" validate:"required,max=2000"`
}

type UpdateCommentRequest struct {
	Body string `json:"body" validate:"required,max=2000"`
}

type CommentResponse struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	AuthorID  *int64    `json:"author_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func FromEntity(c entities.Comment) CommentResponse {
	return CommentResponse{
		ID: c.ID, TaskID: c.TaskID, AuthorID: c.AuthorID, Body: c.Body,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}
