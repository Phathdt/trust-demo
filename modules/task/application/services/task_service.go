// Package services implements use cases on top of the repository and unit-of-work ports.
package services

import (
	"context"
	"strconv"

	"trust-demo/modules/task/application/dto"
	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
	"trust-demo/modules/task/domain/interfaces"
)

type taskService struct {
	repo   interfaces.TaskRepository
	events interfaces.EventRepository
	uow    interfaces.UnitOfWork
}

// NewTaskService reads through repo and events directly; every write goes through uow so a task
// change and its event are committed together.
func NewTaskService(repo interfaces.TaskRepository, events interfaces.EventRepository, uow interfaces.UnitOfWork) interfaces.TaskService {
	return &taskService{repo: repo, events: events, uow: uow}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func (s *taskService) Create(ctx context.Context, actorID int64, in dto.CreateTaskRequest) (dto.TaskResponse, error) {
	if err := entities.ValidateProjectID(in.ProjectID); err != nil {
		return dto.TaskResponse{}, err
	}
	if err := entities.ValidateAssigneeID(in.AssigneeID); err != nil {
		return dto.TaskResponse{}, err
	}
	title, err := entities.NormalizeTitle(in.Title)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	var created entities.Task
	err = s.uow.Do(ctx, func(ctx context.Context, r interfaces.Repositories) error {
		t, err := r.Tasks.Create(ctx, in.ProjectID, in.AssigneeID, title)
		if err != nil {
			return err
		}
		created = t
		_, err = r.Events.Record(ctx, t.ID, actorID, entities.EventCreated, "", itoa(t.AssigneeID))
		return err
	})
	if err != nil {
		return dto.TaskResponse{}, err
	}
	return dto.FromEntity(created), nil
}

func (s *taskService) Get(ctx context.Context, id int64) (dto.TaskResponse, error) {
	t, err := s.repo.Get(ctx, id)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	return dto.FromEntity(t), nil
}

func (s *taskService) List(ctx context.Context, projectID *int64) ([]dto.TaskResponse, error) {
	ts, err := s.repo.List(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.TaskResponse, 0, len(ts))
	for _, t := range ts {
		out = append(out, dto.FromEntity(t))
	}
	return out, nil
}

// UpdateStatus changes the status and records the change. Setting the current status again is a
// no-op that writes nothing.
func (s *taskService) UpdateStatus(ctx context.Context, actorID, taskID int64, in dto.UpdateStatusRequest) (dto.TaskResponse, error) {
	st, err := entities.ParseStatus(in.Status)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	var out entities.Task
	err = s.uow.Do(ctx, func(ctx context.Context, r interfaces.Repositories) error {
		cur, err := r.Tasks.GetForUpdate(ctx, taskID)
		if err != nil {
			return err
		}
		out = cur
		if cur.Status == st {
			return nil
		}
		if out, err = r.Tasks.UpdateStatus(ctx, taskID, st); err != nil {
			return err
		}
		_, err = r.Events.Record(ctx, taskID, actorID, entities.EventStatusChanged, string(cur.Status), string(st))
		return err
	})
	if err != nil {
		return dto.TaskResponse{}, err
	}
	return dto.FromEntity(out), nil
}

// UpdateAssignee reassigns one task and records it. Assigning the current assignee is a no-op.
func (s *taskService) UpdateAssignee(ctx context.Context, actorID, taskID int64, in dto.UpdateAssigneeRequest) (dto.TaskResponse, error) {
	if err := entities.ValidateAssigneeID(in.AssigneeID); err != nil {
		return dto.TaskResponse{}, err
	}
	var out entities.Task
	err := s.uow.Do(ctx, func(ctx context.Context, r interfaces.Repositories) error {
		cur, err := r.Tasks.GetForUpdate(ctx, taskID)
		if err != nil {
			return err
		}
		out = cur
		if cur.AssigneeID == in.AssigneeID {
			return nil
		}
		if out, err = r.Tasks.UpdateAssignee(ctx, taskID, in.AssigneeID); err != nil {
			return err
		}
		_, err = r.Events.Record(ctx, taskID, actorID, entities.EventAssigned, itoa(cur.AssigneeID), itoa(in.AssigneeID))
		return err
	})
	if err != nil {
		return dto.TaskResponse{}, err
	}
	return dto.FromEntity(out), nil
}

// ReassignAll hands every task FromUserID holds in the project to ToUserID, one event per task.
// It is a single transaction: if any step fails (for example ToUserID is not a member) no task
// moves and no event is written.
func (s *taskService) ReassignAll(ctx context.Context, actorID int64, in dto.ReassignRequest) (dto.ReassignResponse, error) {
	if err := entities.ValidateProjectID(in.ProjectID); err != nil {
		return dto.ReassignResponse{}, err
	}
	if err := entities.ValidateAssigneeID(in.FromUserID); err != nil {
		return dto.ReassignResponse{}, err
	}
	if err := entities.ValidateAssigneeID(in.ToUserID); err != nil {
		return dto.ReassignResponse{}, err
	}
	if in.FromUserID == in.ToUserID {
		return dto.ReassignResponse{}, exceptions.ErrSameAssignee
	}
	moved := []dto.TaskResponse{}
	err := s.uow.Do(ctx, func(ctx context.Context, r interfaces.Repositories) error {
		moved = moved[:0]
		tasks, err := r.Tasks.ListByAssigneeForUpdate(ctx, in.ProjectID, in.FromUserID)
		if err != nil {
			return err
		}
		for _, t := range tasks {
			u, err := r.Tasks.UpdateAssignee(ctx, t.ID, in.ToUserID)
			if err != nil {
				return err
			}
			if _, err := r.Events.Record(ctx, t.ID, actorID, entities.EventAssigned, itoa(in.FromUserID), itoa(in.ToUserID)); err != nil {
				return err
			}
			moved = append(moved, dto.FromEntity(u))
		}
		return nil
	})
	if err != nil {
		return dto.ReassignResponse{}, err
	}
	return dto.ReassignResponse{Reassigned: len(moved), Tasks: moved}, nil
}

// Events fails with ErrNotFound for an unknown task instead of returning an empty trail.
func (s *taskService) Events(ctx context.Context, taskID int64) ([]dto.EventResponse, error) {
	if _, err := s.repo.Get(ctx, taskID); err != nil {
		return nil, err
	}
	es, err := s.events.List(ctx, taskID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.EventResponse, 0, len(es))
	for _, e := range es {
		out = append(out, dto.EventFromEntity(e))
	}
	return out, nil
}

func (s *taskService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
