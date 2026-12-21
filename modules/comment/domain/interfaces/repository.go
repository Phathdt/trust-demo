package interfaces

import (
	"context"

	"trust-demo/modules/comment/domain/entities"
)

// CommentRepository is implemented by the infrastructure layer.
type CommentRepository interface {
	// Create fails with ErrTaskNotFound for an unknown task and ErrAuthorNotMember when the
	// author does not belong to the task's project.
	Create(ctx context.Context, taskID, authorID int64, body string) (entities.Comment, error)
	Get(ctx context.Context, id int64) (entities.Comment, error)
	TaskExists(ctx context.Context, taskID int64) (bool, error)
	ListByTask(ctx context.Context, taskID int64) ([]entities.Comment, error)
	UpdateBody(ctx context.Context, id int64, body string) (entities.Comment, error)
	Delete(ctx context.Context, id int64) error
}
