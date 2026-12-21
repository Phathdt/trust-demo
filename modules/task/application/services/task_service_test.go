package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"trust-demo/modules/task/application/dto"
	"trust-demo/modules/task/application/services"
	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
)

type fakeRepo struct {
	created  []string
	assigned []int64
}

func (f *fakeRepo) Create(_ context.Context, projectID, assigneeID int64, title string) (entities.Task, error) {
	f.created = append(f.created, title)
	return entities.Task{ID: 1, ProjectID: projectID, AssigneeID: assigneeID, Title: title, Status: entities.StatusTodo}, nil
}
func (f *fakeRepo) Get(context.Context, int64) (entities.Task, error) {
	return entities.Task{}, exceptions.ErrNotFound
}
func (f *fakeRepo) List(context.Context, *int64) ([]entities.Task, error) { return nil, nil }
func (f *fakeRepo) Delete(context.Context, int64) error                   { return exceptions.ErrNotFound }
func (f *fakeRepo) UpdateAssignee(_ context.Context, id, assigneeID int64) (entities.Task, error) {
	f.assigned = append(f.assigned, assigneeID)
	return entities.Task{ID: id, AssigneeID: assigneeID}, nil
}
func (f *fakeRepo) UpdateStatus(_ context.Context, id int64, s entities.Status) (entities.Task, error) {
	return entities.Task{ID: id, Status: s}, nil
}

func TestCreateTrimsAndRejectsBlank(t *testing.T) {
	repo := &fakeRepo{}
	svc := services.NewTaskService(repo)

	out, err := svc.Create(context.Background(), dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: "  write tests  "})
	if err != nil || out.Title != "write tests" {
		t.Fatalf("got %+v, %v", out, err)
	}
	if _, err := svc.Create(context.Background(), dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: "   "}); !errors.Is(err, exceptions.ErrInvalidTitle) {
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

func TestCreateRejectsInvalidProjectID(t *testing.T) {
	repo := &fakeRepo{}
	svc := services.NewTaskService(repo)
	for _, id := range []int64{0, -1} {
		if _, err := svc.Create(context.Background(), dto.CreateTaskRequest{ProjectID: id, AssigneeID: 1, Title: "x"}); !errors.Is(err, exceptions.ErrInvalidProject) {
			t.Fatalf("project_id %d: want ErrInvalidProject, got %v", id, err)
		}
	}
	if len(repo.created) != 0 {
		t.Fatalf("invalid project must not reach the repo, created=%v", repo.created)
	}
}

func TestCreateRejectsInvalidAssigneeID(t *testing.T) {
	repo := &fakeRepo{}
	svc := services.NewTaskService(repo)
	for _, id := range []int64{0, -1} {
		if _, err := svc.Create(context.Background(), dto.CreateTaskRequest{ProjectID: 1, AssigneeID: id, Title: "x"}); !errors.Is(err, exceptions.ErrInvalidAssignee) {
			t.Fatalf("assignee_id %d: want ErrInvalidAssignee, got %v", id, err)
		}
	}
	if len(repo.created) != 0 {
		t.Fatalf("invalid assignee must not reach the repo, created=%v", repo.created)
	}
}

func TestUpdateAssignee(t *testing.T) {
	repo := &fakeRepo{}
	svc := services.NewTaskService(repo)

	out, err := svc.UpdateAssignee(context.Background(), 1, dto.UpdateAssigneeRequest{AssigneeID: 7})
	if err != nil || out.AssigneeID != 7 {
		t.Fatalf("got %+v, %v", out, err)
	}
	for _, id := range []int64{0, -3} {
		if _, err := svc.UpdateAssignee(context.Background(), 1, dto.UpdateAssigneeRequest{AssigneeID: id}); !errors.Is(err, exceptions.ErrInvalidAssignee) {
			t.Fatalf("assignee_id %d: want ErrInvalidAssignee, got %v", id, err)
		}
	}
	if len(repo.assigned) != 1 {
		t.Fatalf("invalid assignee must not reach the repo, assigned=%v", repo.assigned)
	}
}

func TestCreateEnforcesTitleLength(t *testing.T) {
	repo := &fakeRepo{}
	svc := services.NewTaskService(repo)
	ok := dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: strings.Repeat("é", 200)} // runes, not bytes
	if _, err := svc.Create(context.Background(), ok); err != nil {
		t.Fatalf("200 characters must pass: %v", err)
	}
	tooLong := dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: strings.Repeat("é", 201)}
	if _, err := svc.Create(context.Background(), tooLong); !errors.Is(err, exceptions.ErrInvalidTitle) {
		t.Fatalf("want ErrInvalidTitle, got %v", err)
	}
	if len(repo.created) != 1 {
		t.Fatalf("over-long title must not reach the repo, created=%v", repo.created)
	}
}
