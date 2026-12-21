package services_test

import (
	"context"
	"errors"
	"testing"

	"trust-demo/modules/user/application/dto"
	"trust-demo/modules/user/application/services"
	"trust-demo/modules/user/domain/entities"
	"trust-demo/modules/user/domain/exceptions"
)

type fakeRepo struct{ created []string }

func (f *fakeRepo) Create(_ context.Context, name, email string) (entities.User, error) {
	f.created = append(f.created, email)
	return entities.User{ID: 1, Name: name, Email: email}, nil
}
func (f *fakeRepo) Get(context.Context, int64) (entities.User, error) {
	return entities.User{}, exceptions.ErrNotFound
}
func (f *fakeRepo) List(context.Context) ([]entities.User, error) { return nil, nil }
func (f *fakeRepo) Delete(context.Context, int64) error           { return exceptions.ErrNotFound }
func (f *fakeRepo) Update(_ context.Context, id int64, name, email string) (entities.User, error) {
	return entities.User{ID: id, Name: name, Email: email}, nil
}

func TestCreateNormalizesAndValidates(t *testing.T) {
	repo := &fakeRepo{}
	svc := services.NewUserService(repo)

	out, err := svc.Create(context.Background(), dto.CreateUserRequest{Name: " Ada ", Email: "  Ada@Example.COM "})
	if err != nil || out.Name != "Ada" || out.Email != "ada@example.com" {
		t.Fatalf("got %+v, %v", out, err)
	}
	cases := []struct {
		name, email string
		want        error
	}{
		{"  ", "a@b.co", exceptions.ErrInvalidName},
		{"Ada", "no-at-sign", exceptions.ErrInvalidEmail},
		{"Ada", "@b.co", exceptions.ErrInvalidEmail},
		{"Ada", "a@", exceptions.ErrInvalidEmail},
		{"Ada", "a@b@c", exceptions.ErrInvalidEmail},
		{"Ada", "a b@c.co", exceptions.ErrInvalidEmail},
	}
	for _, c := range cases {
		if _, err := svc.Create(context.Background(), dto.CreateUserRequest{Name: c.name, Email: c.email}); !errors.Is(err, c.want) {
			t.Fatalf("%q/%q: want %v, got %v", c.name, c.email, c.want, err)
		}
	}
	if len(repo.created) != 1 {
		t.Fatalf("invalid input must not reach the repo, created=%v", repo.created)
	}
}
