// Package repositories adapts sqlc-generated queries to the domain repository port.
package repositories

import (
	"context"
	"errors"

	"github.com/guregu/null/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
	"trust-demo/modules/task/domain/interfaces"
	"trust-demo/modules/task/infrastructure/query/gen"
)

type taskRepository struct {
	q *gen.Queries
}

func NewTaskRepository(db gen.DBTX) interfaces.TaskRepository {
	return &taskRepository{q: gen.New(db)}
}

func toEntity(t *gen.Task) entities.Task {
	if t == nil {
		return entities.Task{}
	}
	return entities.Task{ID: t.ID, ProjectID: t.ProjectID, AssigneeID: t.AssigneeID, Title: t.Title, Status: entities.Status(t.Status), CreatedAt: t.CreatedAt}
}

// foreignKeyViolation is the Postgres SQLSTATE for a missing referenced row.
const foreignKeyViolation = "23503"

func mapErr(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return exceptions.ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation:
		// Told apart by constraint name. When the project itself is missing the member key
		// fails too, so that case may surface as ErrAssigneeNotMember.
		switch pgErr.ConstraintName {
		case "tasks_assignee_fkey":
			return exceptions.ErrAssigneeNotMember
		case "tasks_project_id_fkey":
			return exceptions.ErrProjectNotFound
		}
	}
	return err
}

func (r *taskRepository) Create(ctx context.Context, projectID, assigneeID int64, title string) (entities.Task, error) {
	t, err := r.q.CreateTask(ctx, gen.CreateTaskParams{ProjectID: projectID, AssigneeID: assigneeID, Title: title})
	return toEntity(t), mapErr(err)
}

func (r *taskRepository) Get(ctx context.Context, id int64) (entities.Task, error) {
	t, err := r.q.GetTask(ctx, id)
	return toEntity(t), mapErr(err)
}

func (r *taskRepository) List(ctx context.Context, projectID *int64) ([]entities.Task, error) {
	// A nil projectID becomes NULL, which disables the filter in the query.
	rows, err := r.q.ListTasks(ctx, null.IntFromPtr(projectID))
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]entities.Task, 0, len(rows))
	for _, t := range rows {
		out = append(out, toEntity(t))
	}
	return out, nil
}

func (r *taskRepository) UpdateStatus(ctx context.Context, id int64, status entities.Status) (entities.Task, error) {
	t, err := r.q.UpdateTaskStatus(ctx, gen.UpdateTaskStatusParams{ID: id, Status: string(status)})
	return toEntity(t), mapErr(err)
}

func (r *taskRepository) Delete(ctx context.Context, id int64) error {
	n, err := r.q.DeleteTask(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return exceptions.ErrNotFound
	}
	return nil
}

func (r *taskRepository) UpdateAssignee(ctx context.Context, id, assigneeID int64) (entities.Task, error) {
	t, err := r.q.UpdateTaskAssignee(ctx, gen.UpdateTaskAssigneeParams{ID: id, AssigneeID: assigneeID})
	return toEntity(t), mapErr(err)
}

func (r *taskRepository) GetForUpdate(ctx context.Context, id int64) (entities.Task, error) {
	t, err := r.q.GetTaskForUpdate(ctx, id)
	return toEntity(t), mapErr(err)
}

func (r *taskRepository) ListByAssigneeForUpdate(ctx context.Context, projectID, assigneeID int64) ([]entities.Task, error) {
	rows, err := r.q.ListTasksByAssigneeForUpdate(ctx, gen.ListTasksByAssigneeForUpdateParams{ProjectID: projectID, AssigneeID: assigneeID})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]entities.Task, 0, len(rows))
	for _, t := range rows {
		out = append(out, toEntity(t))
	}
	return out, nil
}
