package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"trust-demo/modules/comment/application/dto"
	"trust-demo/modules/comment/application/services"
	"trust-demo/modules/comment/domain/entities"
	"trust-demo/modules/comment/domain/exceptions"
)

type fakeRepo struct {
	created    []string
	taskExists bool
}

func (f *fakeRepo) Create(_ context.Context, taskID, authorID int64, body string) (entities.Comment, error) {
	f.created = append(f.created, body)
	return entities.Comment{ID: 1, TaskID: taskID, AuthorID: &authorID, Body: body}, nil
}
func (f *fakeRepo) Get(context.Context, int64) (entities.Comment, error) {
	return entities.Comment{}, exceptions.ErrNotFound
}
func (f *fakeRepo) TaskExists(context.Context, int64) (bool, error) { return f.taskExists, nil }
func (f *fakeRepo) ListByTask(context.Context, int64) ([]entities.Comment, error) {
	return nil, nil
}
func (f *fakeRepo) UpdateBody(_ context.Context, id int64, body string) (entities.Comment, error) {
	return entities.Comment{ID: id, Body: body}, nil
}
func (f *fakeRepo) Delete(context.Context, int64) error { return exceptions.ErrNotFound }

func TestCreateValidatesAuthorAndBody(t *testing.T) {
	repo := &fakeRepo{}
	svc := services.NewCommentService(repo)

	out, err := svc.Create(context.Background(), 1, dto.CreateCommentRequest{AuthorID: 2, Body: "  looks good  "})
	if err != nil || out.Body != "looks good" || out.AuthorID == nil || *out.AuthorID != 2 {
		t.Fatalf("got %+v, %v", out, err)
	}
	cases := []struct {
		name string
		in   dto.CreateCommentRequest
		want error
	}{
		{"zero author", dto.CreateCommentRequest{AuthorID: 0, Body: "x"}, exceptions.ErrInvalidAuthor},
		{"negative author", dto.CreateCommentRequest{AuthorID: -1, Body: "x"}, exceptions.ErrInvalidAuthor},
		{"blank body", dto.CreateCommentRequest{AuthorID: 1, Body: "   "}, exceptions.ErrInvalidBody},
		{"too long body", dto.CreateCommentRequest{AuthorID: 1, Body: strings.Repeat("x", 2001)}, exceptions.ErrInvalidBody},
	}
	for _, c := range cases {
		if _, err := svc.Create(context.Background(), 1, c.in); !errors.Is(err, c.want) {
			t.Fatalf("%s: want %v, got %v", c.name, c.want, err)
		}
	}
	if len(repo.created) != 1 {
		t.Fatalf("invalid input must not reach the repo, created=%v", repo.created)
	}
}

func TestUpdateValidatesBody(t *testing.T) {
	svc := services.NewCommentService(&fakeRepo{})
	if _, err := svc.Update(context.Background(), 1, dto.UpdateCommentRequest{Body: ""}); !errors.Is(err, exceptions.ErrInvalidBody) {
		t.Fatalf("want ErrInvalidBody, got %v", err)
	}
}

func TestListByTaskUnknownTaskIsNotFound(t *testing.T) {
	svc := services.NewCommentService(&fakeRepo{taskExists: false})
	if _, err := svc.ListByTask(context.Background(), 99); !errors.Is(err, exceptions.ErrTaskNotFound) {
		t.Fatalf("want ErrTaskNotFound, got %v", err)
	}
	svc = services.NewCommentService(&fakeRepo{taskExists: true})
	if out, err := svc.ListByTask(context.Background(), 1); err != nil || out == nil {
		t.Fatalf("known task: want empty non-nil list, got %+v, %v", out, err)
	}
}
