package services_test

import (
	"context"
	"errors"
	"testing"

	"trust-demo/modules/task/application/dto"
	"trust-demo/modules/task/application/services"
	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
)

type fakeRepo struct{ created []string }

func (f *fakeRepo) Create(_ context.Context, title string) (entities.Task, error) {
	f.created = append(f.created, title)
	return entities.Task{ID: 1, Title: title, Status: entities.StatusTodo}, nil
}
func (f *fakeRepo) Get(context.Context, int64) (entities.Task, error) {
	return entities.Task{}, exceptions.ErrNotFound
}
func (f *fakeRepo) List(context.Context) ([]entities.Task, error) { return nil, nil }
func (f *fakeRepo) Delete(context.Context, int64) error           { return exceptions.ErrNotFound }
func (f *fakeRepo) UpdateStatus(_ context.Context, id int64, s entities.Status) (entities.Task, error) {
	return entities.Task{ID: id, Status: s}, nil
}

func TestCreateTrimsAndRejectsBlank(t *testing.T) {
	repo := &fakeRepo{}
	svc := services.NewTaskService(repo)

	out, err := svc.Create(context.Background(), dto.CreateTaskRequest{Title: "  write tests  "})
	if err != nil || out.Title != "write tests" {
		t.Fatalf("got %+v, %v", out, err)
	}
	if _, err := svc.Create(context.Background(), dto.CreateTaskRequest{Title: "   "}); !errors.Is(err, exceptions.ErrInvalidTitle) {
		t.Fatalf("want ErrInvalidTitle, got %v", err)
	}
	if len(repo.created) != 1 {
		t.Fatalf("blank title must not reach the repo, created=%v", repo.created)
	}
}

func TestUpdateStatusRejectsUnknown(t *testing.T) {
	svc := services.NewTaskService(&fakeRepo{})
	if _, err := svc.UpdateStatus(context.Background(), 1, dto.UpdateStatusRequest{Status: "nope"}); !errors.Is(err, exceptions.ErrInvalidStatus) {
		t.Fatalf("want ErrInvalidStatus, got %v", err)
	}
}
