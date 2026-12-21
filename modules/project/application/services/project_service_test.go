package services_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"trust-demo/modules/project/application/dto"
	"trust-demo/modules/project/application/services"
	"trust-demo/modules/project/domain/entities"
	"trust-demo/modules/project/domain/exceptions"
	"trust-demo/modules/project/domain/interfaces"
)

// unknownUser is an id the fake refuses, like a user that does not exist.
const unknownUser = int64(404)

type fakeRepo struct {
	created []string
	members []int64
}

// fakeUoW snapshots the fake and restores it when the body fails, like a real rollback.
type fakeUoW struct{ repo *fakeRepo }

func (u fakeUoW) Do(ctx context.Context, fn func(context.Context, interfaces.ProjectRepository) error) error {
	created, members := slices.Clone(u.repo.created), slices.Clone(u.repo.members)
	if err := fn(ctx, u.repo); err != nil {
		u.repo.created, u.repo.members = created, members
		return err
	}
	return nil
}

func newService(repo *fakeRepo) interfaces.ProjectService {
	return services.NewProjectService(repo, fakeUoW{repo})
}

func (f *fakeRepo) Create(_ context.Context, name, desc string) (entities.Project, error) {
	f.created = append(f.created, name)
	return entities.Project{ID: 1, Name: name, Description: desc}, nil
}
func (f *fakeRepo) Get(context.Context, int64) (entities.Project, error) {
	return entities.Project{}, exceptions.ErrNotFound
}
func (f *fakeRepo) List(context.Context) ([]entities.Project, error) { return nil, nil }
func (f *fakeRepo) Delete(context.Context, int64) error              { return exceptions.ErrNotFound }
func (f *fakeRepo) AddMember(_ context.Context, _, userID int64) (entities.Member, error) {
	if userID == unknownUser {
		return entities.Member{}, exceptions.ErrUserNotFound
	}
	f.members = append(f.members, userID)
	return entities.Member{UserID: userID}, nil
}
func (f *fakeRepo) RemoveMember(context.Context, int64, int64) error {
	return exceptions.ErrMemberNotFound
}
func (f *fakeRepo) ListMembers(context.Context, int64) ([]entities.Member, error) {
	return nil, nil
}
func (f *fakeRepo) Update(_ context.Context, id int64, name, desc string) (entities.Project, error) {
	return entities.Project{ID: id, Name: name, Description: desc}, nil
}

func TestCreateValidatesName(t *testing.T) {
	repo := &fakeRepo{}
	svc := newService(repo)

	out, err := svc.Create(context.Background(), dto.CreateProjectRequest{Name: "  Roadmap  "})
	if err != nil || out.Name != "Roadmap" {
		t.Fatalf("got %+v, %v", out, err)
	}
	for _, bad := range []string{"   ", strings.Repeat("x", 101)} {
		if _, err := svc.Create(context.Background(), dto.CreateProjectRequest{Name: bad}); !errors.Is(err, exceptions.ErrInvalidName) {
			t.Fatalf("name %q: want ErrInvalidName, got %v", bad, err)
		}
	}
	if len(repo.created) != 1 {
		t.Fatalf("invalid names must not reach the repo, created=%v", repo.created)
	}
}

func TestUpdateValidatesName(t *testing.T) {
	svc := newService(&fakeRepo{})
	if _, err := svc.Update(context.Background(), 1, dto.UpdateProjectRequest{Name: ""}); !errors.Is(err, exceptions.ErrInvalidName) {
		t.Fatalf("want ErrInvalidName, got %v", err)
	}
}

func TestAddMemberRejectsInvalidUserID(t *testing.T) {
	svc := newService(&fakeRepo{})
	for _, id := range []int64{0, -5} {
		if _, err := svc.AddMember(context.Background(), 1, dto.AddMemberRequest{UserID: id}); !errors.Is(err, exceptions.ErrInvalidUser) {
			t.Fatalf("user_id %d: want ErrInvalidUser, got %v", id, err)
		}
	}
}

func TestListMembersUnknownProjectIsNotFound(t *testing.T) {
	svc := newService(&fakeRepo{})
	if _, err := svc.ListMembers(context.Background(), 99); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestDescriptionLengthIsEnforced(t *testing.T) {
	svc := newService(&fakeRepo{})
	ctx := context.Background()
	if _, err := svc.Create(ctx, dto.CreateProjectRequest{Name: "p", Description: strings.Repeat("é", 2000)}); err != nil {
		t.Fatalf("2000 characters must pass: %v", err)
	}
	long := strings.Repeat("é", 2001)
	if _, err := svc.Create(ctx, dto.CreateProjectRequest{Name: "p", Description: long}); !errors.Is(err, exceptions.ErrInvalidDescription) {
		t.Fatalf("create: want ErrInvalidDescription, got %v", err)
	}
	if _, err := svc.Update(ctx, 1, dto.UpdateProjectRequest{Name: "p", Description: long}); !errors.Is(err, exceptions.ErrInvalidDescription) {
		t.Fatalf("update: want ErrInvalidDescription, got %v", err)
	}
}

func TestCreateWithMembers(t *testing.T) {
	repo := &fakeRepo{}
	out, err := newService(repo).Create(context.Background(), dto.CreateProjectRequest{Name: "p", MemberIDs: []int64{3, 5, 3}})
	if err != nil || len(out.Members) != 2 || out.Members[0].UserID != 3 || out.Members[1].UserID != 5 {
		t.Fatalf("got %+v, %v (duplicates must collapse, order kept)", out, err)
	}
	if !slices.Equal(repo.members, []int64{3, 5}) {
		t.Fatalf("members = %v", repo.members)
	}
}

func TestCreateWithMembersIsAllOrNothing(t *testing.T) {
	repo := &fakeRepo{}
	_, err := newService(repo).Create(context.Background(), dto.CreateProjectRequest{Name: "p", MemberIDs: []int64{3, unknownUser, 5}})
	if !errors.Is(err, exceptions.ErrUserNotFound) {
		t.Fatalf("want ErrUserNotFound, got %v", err)
	}
	if len(repo.created) != 0 || len(repo.members) != 0 {
		t.Fatalf("project=%v members=%v, a failed member must undo the project and earlier members", repo.created, repo.members)
	}
}

func TestCreateRejectsInvalidMemberIDsBeforeWriting(t *testing.T) {
	repo := &fakeRepo{}
	if _, err := newService(repo).Create(context.Background(), dto.CreateProjectRequest{Name: "p", MemberIDs: []int64{3, 0}}); !errors.Is(err, exceptions.ErrInvalidUser) {
		t.Fatalf("want ErrInvalidUser, got %v", err)
	}
	if len(repo.created) != 0 {
		t.Fatalf("invalid ids must not reach the repo, created=%v", repo.created)
	}
}
