package interfaces

import (
	"context"

	"trust-demo/modules/task/domain/entities"
)

// TaskRepository is implemented by the infrastructure layer.
type TaskRepository interface {
	Create(ctx context.Context, projectID, assigneeID int64, title string) (entities.Task, error)
	Get(ctx context.Context, id int64) (entities.Task, error)
	// List returns all tasks, or only those of projectID when it is non-nil.
	List(ctx context.Context, projectID *int64) ([]entities.Task, error)
	UpdateStatus(ctx context.Context, id int64, status entities.Status) (entities.Task, error)
	// UpdateAssignee fails with ErrAssigneeNotMember when the user is not in the task's project.
	UpdateAssignee(ctx context.Context, id, assigneeID int64) (entities.Task, error)
	Delete(ctx context.Context, id int64) error
	// GetForUpdate reads a task and locks it until the surrounding transaction ends.
	GetForUpdate(ctx context.Context, id int64) (entities.Task, error)
	// ListByAssigneeForUpdate locks and returns the tasks of one project assigned to one user.
	ListByAssigneeForUpdate(ctx context.Context, projectID, assigneeID int64) ([]entities.Task, error)
}

// EventRepository stores and reads the audit trail of tasks.
type EventRepository interface {
	// Record fails with ErrNotFound for an unknown task and ErrActorNotFound for an unknown actor.
	Record(ctx context.Context, taskID, actorID int64, kind entities.EventKind, from, to string) (entities.Event, error)
	List(ctx context.Context, taskID int64) ([]entities.Event, error)
}

// Repositories are the repositories bound to one transaction.
type Repositories struct {
	Tasks  TaskRepository
	Events EventRepository
}

// UnitOfWork runs fn in one transaction: it commits when fn returns nil and rolls back on any
// error, so the writes of every repository in r succeed or fail together.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context, r Repositories) error) error
}
