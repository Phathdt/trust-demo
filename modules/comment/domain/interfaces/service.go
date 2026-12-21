// Package interfaces declares the ports between layers.
package interfaces

import (
	"context"

	"trust-demo/modules/comment/application/dto"
)

// CommentService is consumed by the HTTP handlers (cmd/handlers).
type CommentService interface {
	Create(ctx context.Context, taskID int64, in dto.CreateCommentRequest) (dto.CommentResponse, error)
	Get(ctx context.Context, id int64) (dto.CommentResponse, error)
	ListByTask(ctx context.Context, taskID int64) ([]dto.CommentResponse, error)
	Update(ctx context.Context, id int64, in dto.UpdateCommentRequest) (dto.CommentResponse, error)
	Delete(ctx context.Context, id int64) error
}
