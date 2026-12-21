package repositories

import (
	"context"
	"errors"

	"github.com/guregu/null/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
	"trust-demo/modules/task/domain/interfaces"
	"trust-demo/modules/task/infrastructure/query/gen"
)

type eventRepository struct {
	q *gen.Queries
}

func NewEventRepository(db gen.DBTX) interfaces.EventRepository {
	return &eventRepository{q: gen.New(db)}
}

func eventToEntity(e *gen.TaskEvent) entities.Event {
	return entities.Event{
		ID: e.ID, TaskID: e.TaskID, ActorID: e.ActorID.Ptr(), Kind: entities.EventKind(e.Kind),
		From: e.FromValue, To: e.ToValue, CreatedAt: e.CreatedAt,
	}
}

func mapEventErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		switch pgErr.ConstraintName {
		case "task_events_task_id_fkey":
			return exceptions.ErrNotFound
		case "task_events_actor_fkey":
			return exceptions.ErrActorNotFound
		}
	}
	return err
}

func (r *eventRepository) Record(ctx context.Context, taskID, actorID int64, kind entities.EventKind, from, to string) (entities.Event, error) {
	e, err := r.q.CreateTaskEvent(ctx, gen.CreateTaskEventParams{
		TaskID: taskID, ActorID: null.IntFrom(actorID), Kind: string(kind), FromValue: from, ToValue: to,
	})
	if err != nil {
		return entities.Event{}, mapEventErr(err)
	}
	return eventToEntity(e), nil
}

func (r *eventRepository) List(ctx context.Context, taskID int64) ([]entities.Event, error) {
	rows, err := r.q.ListTaskEvents(ctx, taskID)
	if err != nil {
		return nil, err
	}
	out := make([]entities.Event, 0, len(rows))
	for _, e := range rows {
		out = append(out, eventToEntity(e))
	}
	return out, nil
}
