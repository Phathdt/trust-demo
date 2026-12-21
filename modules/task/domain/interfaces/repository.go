package interfaces

import (
	"context"

	"trust-demo/modules/task/domain/entities"
)

// TaskRepository is implemented by the infrastructure layer.
type TaskRepository interface {
	Create(ctx context.Context, projectID int64, title string) (entities.Task, error)
	Get(ctx context.Context, id int64) (entities.Task, error)
	// List returns all tasks, or only those of projectID when it is non-nil.
	List(ctx context.Context, projectID *int64) ([]entities.Task, error)
	UpdateStatus(ctx context.Context, id int64, status entities.Status) (entities.Task, error)
	Delete(ctx context.Context, id int64) error
}
