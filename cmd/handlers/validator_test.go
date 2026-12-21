package handlers_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"

	"trust-demo/cmd/handlers"
	authdto "trust-demo/modules/auth/application/dto"
	commentdto "trust-demo/modules/comment/application/dto"
	projectdto "trust-demo/modules/project/application/dto"
	taskdto "trust-demo/modules/task/application/dto"
	userdto "trust-demo/modules/user/application/dto"
)

// failedFields returns the JSON names of the fields whose rules failed.
func failedFields(t *testing.T, in any) map[string]string {
	t.Helper()
	err := handlers.NewValidator().Validate(in)
	if err == nil {
		return nil
	}
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		t.Fatalf("unexpected error type: %v", err)
	}
	out := map[string]string{}
	for _, e := range verrs {
		out[e.Field()] = e.Tag()
	}
	return out
}

func TestRequestTags(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want map[string]string // nil means valid
	}{
		{"valid user", &userdto.CreateUserRequest{Name: "Ada", Email: "ada@example.com"}, nil},
		{"user missing everything", &userdto.CreateUserRequest{}, map[string]string{"name": "required", "email": "required"}},
		// Email shape is left to the domain, which trims and lowercases before checking.
		{"user padded email", &userdto.CreateUserRequest{Name: "Ada", Email: "  ADA@Example.com "}, nil},
		{"user long name", &userdto.CreateUserRequest{Name: strings.Repeat("a", 101), Email: "a@b.co"}, map[string]string{"name": "max"}},
		{"valid register", &authdto.RegisterRequest{Name: "Ada", Email: "a@b.co", Password: "correct horse"}, nil},
		{"register no password", &authdto.RegisterRequest{Name: "Ada", Email: "a@b.co"}, map[string]string{"password": "required"}},
		{"login empty", &authdto.LoginRequest{}, map[string]string{"email": "required", "password": "required"}},
		{"task zero ids", &taskdto.CreateTaskRequest{Title: "t"}, map[string]string{"project_id": "gt", "assignee_id": "gt"}},
		{"task negative id", &taskdto.CreateTaskRequest{ProjectID: -1, AssigneeID: 1, Title: "t"}, map[string]string{"project_id": "gt"}},
		{"title too long", &taskdto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: strings.Repeat("t", 201)}, map[string]string{"title": "max"}},
		{"title max length", &taskdto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: strings.Repeat("t", 200)}, nil},
		{"description too long", &projectdto.CreateProjectRequest{Name: "p", Description: strings.Repeat("d", 2001)}, map[string]string{"description": "max"}},
		{"status unknown", &taskdto.UpdateStatusRequest{Status: "nope"}, map[string]string{"status": "oneof"}},
		{"status valid", &taskdto.UpdateStatusRequest{Status: "doing"}, nil},
		{"comment too long", &commentdto.CreateCommentRequest{AuthorID: 1, Body: strings.Repeat("x", 2001)}, map[string]string{"body": "max"}},
		{"comment max length", &commentdto.CreateCommentRequest{AuthorID: 1, Body: strings.Repeat("x", 2000)}, nil},
	}
	for _, c := range cases {
		got := failedFields(t, c.in)
		if len(got) != len(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
			continue
		}
		for f, rule := range c.want {
			if got[f] != rule {
				t.Errorf("%s: field %s got rule %q, want %q", c.name, f, got[f], rule)
			}
		}
	}
}
