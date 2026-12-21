package interfaces

import (
	"context"

	"trust-demo/modules/task/domain/entities"
)

// TaskRepository is implemented by the infrastructure layer.
type TaskRepository interface {
	Create(ctx context.Context, title string) (entities.Task, error)
	Get(ctx context.Context, id int64) (entities.Task, error)
	List(ctx context.Context) ([]entities.Task, error)
	UpdateStatus(ctx context.Context, id int64, status entities.Status) (entities.Task, error)
	Delete(ctx context.Context, id int64) error
}
