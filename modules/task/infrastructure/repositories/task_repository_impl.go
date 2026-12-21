// Package repositories adapts sqlc-generated queries to the domain repository port.
package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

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

func toEntity(t gen.Task) entities.Task {
	return entities.Task{ID: t.ID, Title: t.Title, Status: entities.Status(t.Status), CreatedAt: t.CreatedAt.Time}
}

func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return exceptions.ErrNotFound
	}
	return err
}

func (r *taskRepository) Create(ctx context.Context, title string) (entities.Task, error) {
	t, err := r.q.CreateTask(ctx, title)
	return toEntity(t), mapErr(err)
}

func (r *taskRepository) Get(ctx context.Context, id int64) (entities.Task, error) {
	t, err := r.q.GetTask(ctx, id)
	return toEntity(t), mapErr(err)
}

func (r *taskRepository) List(ctx context.Context) ([]entities.Task, error) {
	rows, err := r.q.ListTasks(ctx)
	if err != nil {
		return nil, err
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
