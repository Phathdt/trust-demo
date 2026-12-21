package services_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"trust-demo/modules/task/application/dto"
	"trust-demo/modules/task/application/services"
	"trust-demo/modules/task/domain/entities"
	"trust-demo/modules/task/domain/exceptions"
	"trust-demo/modules/task/domain/interfaces"
)

// store is an in-memory stand-in for the database. Its unit of work snapshots the state and puts
// it back when the transaction body fails, which is what a real rollback does.
type store struct {
	tasks   map[int64]entities.Task
	events  []entities.Event
	nextID  int64
	members map[[2]int64]bool // (project, user)
	// failEventAfter makes Record fail once that many events exist, to force a rollback.
	failEventAfter int
}

func newStore() *store {
	return &store{tasks: map[int64]entities.Task{}, nextID: 1, members: map[[2]int64]bool{}, failEventAfter: -1}
}

func (s *store) addMember(project, user int64) { s.members[[2]int64{project, user}] = true }

type repo struct{ s *store }

func (r repo) Create(_ context.Context, projectID, assigneeID int64, title string) (entities.Task, error) {
	t := entities.Task{ID: r.s.nextID, ProjectID: projectID, AssigneeID: assigneeID, Title: title, Status: entities.StatusTodo}
	r.s.nextID++
	r.s.tasks[t.ID] = t
	return t, nil
}

func (r repo) Get(_ context.Context, id int64) (entities.Task, error) {
	if t, ok := r.s.tasks[id]; ok {
		return t, nil
	}
	return entities.Task{}, exceptions.ErrNotFound
}

func (r repo) GetForUpdate(ctx context.Context, id int64) (entities.Task, error) {
	return r.Get(ctx, id)
}

func (r repo) List(context.Context, *int64) ([]entities.Task, error) { return nil, nil }

func (r repo) Delete(context.Context, int64) error { return exceptions.ErrNotFound }

func (r repo) UpdateStatus(ctx context.Context, id int64, st entities.Status) (entities.Task, error) {
	t, err := r.Get(ctx, id)
	if err != nil {
		return t, err
	}
	t.Status = st
	r.s.tasks[id] = t
	return t, nil
}

func (r repo) UpdateAssignee(ctx context.Context, id, assigneeID int64) (entities.Task, error) {
	t, err := r.Get(ctx, id)
	if err != nil {
		return t, err
	}
	if !r.s.members[[2]int64{t.ProjectID, assigneeID}] {
		return entities.Task{}, exceptions.ErrAssigneeNotMember
	}
	t.AssigneeID = assigneeID
	r.s.tasks[id] = t
	return t, nil
}

func (r repo) ListByAssigneeForUpdate(_ context.Context, projectID, assigneeID int64) ([]entities.Task, error) {
	var out []entities.Task
	for _, t := range r.s.tasks {
		if t.ProjectID == projectID && t.AssigneeID == assigneeID {
			out = append(out, t)
		}
	}
	slices.SortFunc(out, func(a, b entities.Task) int { return int(a.ID - b.ID) })
	return out, nil
}

type events struct{ s *store }

func (e events) Record(_ context.Context, taskID, actorID int64, kind entities.EventKind, from, to string) (entities.Event, error) {
	if e.s.failEventAfter >= 0 && len(e.s.events) >= e.s.failEventAfter {
		return entities.Event{}, errors.New("event store down")
	}
	ev := entities.Event{ID: int64(len(e.s.events) + 1), TaskID: taskID, ActorID: &actorID, Kind: kind, From: from, To: to}
	e.s.events = append(e.s.events, ev)
	return ev, nil
}

func (e events) List(_ context.Context, taskID int64) ([]entities.Event, error) {
	var out []entities.Event
	for _, ev := range e.s.events {
		if ev.TaskID == taskID {
			out = append(out, ev)
		}
	}
	return out, nil
}

type uow struct{ s *store }

func (u uow) Do(ctx context.Context, fn func(ctx context.Context, r interfaces.Repositories) error) error {
	tasks := make(map[int64]entities.Task, len(u.s.tasks))
	for k, v := range u.s.tasks {
		tasks[k] = v
	}
	evs, next := slices.Clone(u.s.events), u.s.nextID
	if err := fn(ctx, interfaces.Repositories{Tasks: repo(u), Events: events(u)}); err != nil {
		u.s.tasks, u.s.events, u.s.nextID = tasks, evs, next
		return err
	}
	return nil
}

func newService(s *store) interfaces.TaskService {
	return services.NewTaskService(repo{s}, events{s}, uow{s})
}

const actor = int64(99)

func TestCreateTrimsRejectsBlankAndRecordsEvent(t *testing.T) {
	s := newStore()
	svc := newService(s)

	out, err := svc.Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 5, Title: "  write tests  "})
	if err != nil || out.Title != "write tests" {
		t.Fatalf("got %+v, %v", out, err)
	}
	if _, err := svc.Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 5, Title: "   "}); !errors.Is(err, exceptions.ErrInvalidTitle) {
		t.Fatalf("want ErrInvalidTitle, got %v", err)
	}
	if len(s.tasks) != 1 || len(s.events) != 1 {
		t.Fatalf("want 1 task and 1 event, got %d and %d", len(s.tasks), len(s.events))
	}
	if e := s.events[0]; e.Kind != entities.EventCreated || e.To != "5" || *e.ActorID != actor {
		t.Fatalf("created event = %+v", e)
	}
}

func TestCreateRollsBackWhenEventFails(t *testing.T) {
	s := newStore()
	s.failEventAfter = 0
	if _, err := newService(s).Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: "x"}); err == nil {
		t.Fatal("expected the event failure to surface")
	}
	if len(s.tasks) != 0 {
		t.Fatalf("task must not survive a failed event, got %v", s.tasks)
	}
}

func TestCreateRejectsInvalidIDs(t *testing.T) {
	s := newStore()
	svc := newService(s)
	for _, id := range []int64{0, -1} {
		if _, err := svc.Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: id, AssigneeID: 1, Title: "x"}); !errors.Is(err, exceptions.ErrInvalidProject) {
			t.Fatalf("project_id %d: want ErrInvalidProject, got %v", id, err)
		}
		if _, err := svc.Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: 1, AssigneeID: id, Title: "x"}); !errors.Is(err, exceptions.ErrInvalidAssignee) {
			t.Fatalf("assignee_id %d: want ErrInvalidAssignee, got %v", id, err)
		}
	}
	if len(s.tasks) != 0 {
		t.Fatalf("invalid ids must not reach the store, got %v", s.tasks)
	}
}

func TestCreateEnforcesTitleLength(t *testing.T) {
	s := newStore()
	svc := newService(s)
	ok := dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: strings.Repeat("é", 200)} // runes, not bytes
	if _, err := svc.Create(context.Background(), actor, ok); err != nil {
		t.Fatalf("200 characters must pass: %v", err)
	}
	tooLong := dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: strings.Repeat("é", 201)}
	if _, err := svc.Create(context.Background(), actor, tooLong); !errors.Is(err, exceptions.ErrInvalidTitle) {
		t.Fatalf("want ErrInvalidTitle, got %v", err)
	}
	if len(s.tasks) != 1 {
		t.Fatalf("over-long title must not reach the store, got %d tasks", len(s.tasks))
	}
}

func TestUpdateStatusRecordsChangeAndSkipsNoOp(t *testing.T) {
	s := newStore()
	svc := newService(s)
	task, _ := svc.Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: "x"})

	if _, err := svc.UpdateStatus(context.Background(), actor, task.ID, dto.UpdateStatusRequest{Status: "nope"}); !errors.Is(err, exceptions.ErrInvalidStatus) {
		t.Fatalf("want ErrInvalidStatus, got %v", err)
	}
	if _, err := svc.UpdateStatus(context.Background(), actor, task.ID, dto.UpdateStatusRequest{Status: "doing"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateStatus(context.Background(), actor, task.ID, dto.UpdateStatusRequest{Status: "doing"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateStatus(context.Background(), actor, 404, dto.UpdateStatusRequest{Status: "done"}); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("unknown task: want ErrNotFound, got %v", err)
	}
	// created + one real change; the repeated "doing" wrote nothing.
	if len(s.events) != 2 || s.events[1].Kind != entities.EventStatusChanged || s.events[1].From != "todo" || s.events[1].To != "doing" {
		t.Fatalf("events = %+v", s.events)
	}
}

func TestUpdateStatusRollsBackWhenEventFails(t *testing.T) {
	s := newStore()
	svc := newService(s)
	task, _ := svc.Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: "x"})
	s.failEventAfter = len(s.events)

	if _, err := svc.UpdateStatus(context.Background(), actor, task.ID, dto.UpdateStatusRequest{Status: "done"}); err == nil {
		t.Fatal("expected the event failure to surface")
	}
	if got := s.tasks[task.ID].Status; got != entities.StatusTodo {
		t.Fatalf("status = %q, the change must roll back with the event", got)
	}
}

func TestUpdateAssignee(t *testing.T) {
	s := newStore()
	s.addMember(1, 1)
	s.addMember(1, 7)
	svc := newService(s)
	task, _ := svc.Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: 1, AssigneeID: 1, Title: "x"})

	out, err := svc.UpdateAssignee(context.Background(), actor, task.ID, dto.UpdateAssigneeRequest{AssigneeID: 7})
	if err != nil || out.AssigneeID != 7 {
		t.Fatalf("got %+v, %v", out, err)
	}
	for _, id := range []int64{0, -3} {
		if _, err := svc.UpdateAssignee(context.Background(), actor, task.ID, dto.UpdateAssigneeRequest{AssigneeID: id}); !errors.Is(err, exceptions.ErrInvalidAssignee) {
			t.Fatalf("assignee_id %d: want ErrInvalidAssignee, got %v", id, err)
		}
	}
	if _, err := svc.UpdateAssignee(context.Background(), actor, task.ID, dto.UpdateAssigneeRequest{AssigneeID: 8}); !errors.Is(err, exceptions.ErrAssigneeNotMember) {
		t.Fatalf("non-member: want ErrAssigneeNotMember, got %v", err)
	}
	last := s.events[len(s.events)-1]
	if len(s.events) != 2 || last.Kind != entities.EventAssigned || last.From != "1" || last.To != "7" {
		t.Fatalf("events = %+v", s.events)
	}
}

func seedReassign(t *testing.T) (*store, interfaces.TaskService) {
	t.Helper()
	s := newStore()
	for _, u := range []int64{1, 2} {
		s.addMember(10, u)
	}
	s.addMember(20, 1) // user 2 is not in project 20
	svc := newService(s)
	for _, in := range []dto.CreateTaskRequest{
		{ProjectID: 10, AssigneeID: 1, Title: "a"}, {ProjectID: 10, AssigneeID: 1, Title: "b"},
		{ProjectID: 10, AssigneeID: 2, Title: "c"}, {ProjectID: 20, AssigneeID: 1, Title: "d"},
	} {
		if _, err := svc.Create(context.Background(), actor, in); err != nil {
			t.Fatal(err)
		}
	}
	return s, svc
}

func TestReassignAllMovesOnlyThatUsersTasksInThatProject(t *testing.T) {
	s, svc := seedReassign(t)
	before := len(s.events)

	out, err := svc.ReassignAll(context.Background(), actor, dto.ReassignRequest{ProjectID: 10, FromUserID: 1, ToUserID: 2})
	if err != nil || out.Reassigned != 2 || len(out.Tasks) != 2 {
		t.Fatalf("got %+v, %v", out, err)
	}
	if s.tasks[1].AssigneeID != 2 || s.tasks[2].AssigneeID != 2 || s.tasks[4].AssigneeID != 1 {
		t.Fatalf("tasks = %+v", s.tasks)
	}
	if got := len(s.events) - before; got != 2 {
		t.Fatalf("want one event per moved task, got %d", got)
	}
}

func TestReassignAllWithNothingToMove(t *testing.T) {
	s, svc := seedReassign(t)
	before := len(s.events)
	out, err := svc.ReassignAll(context.Background(), actor, dto.ReassignRequest{ProjectID: 10, FromUserID: 2, ToUserID: 1})
	if err != nil || out.Reassigned != 1 {
		t.Fatalf("got %+v, %v", out, err)
	}
	out, err = svc.ReassignAll(context.Background(), actor, dto.ReassignRequest{ProjectID: 30, FromUserID: 1, ToUserID: 2})
	if err != nil || out.Reassigned != 0 || out.Tasks == nil {
		t.Fatalf("empty project: got %+v, %v", out, err)
	}
	if len(s.events)-before != 1 {
		t.Fatalf("only the one real move may write an event, got %d", len(s.events)-before)
	}
}

// The target is not a member of project 20, so the whole operation must leave no trace.
func TestReassignAllIsAllOrNothing(t *testing.T) {
	s, svc := seedReassign(t)
	s.addMember(20, 3)
	if _, err := svc.Create(context.Background(), actor, dto.CreateTaskRequest{ProjectID: 20, AssigneeID: 3, Title: "e"}); err != nil {
		t.Fatal(err)
	}
	before, beforeEvents := maps(s.tasks), len(s.events)

	_, err := svc.ReassignAll(context.Background(), actor, dto.ReassignRequest{ProjectID: 20, FromUserID: 1, ToUserID: 2})
	if !errors.Is(err, exceptions.ErrAssigneeNotMember) {
		t.Fatalf("want ErrAssigneeNotMember, got %v", err)
	}
	if !slices.Equal(maps(s.tasks), before) || len(s.events) != beforeEvents {
		t.Fatal("a failed reassign must leave tasks and events untouched")
	}
}

// Every task moves, then the last event write fails: the moves must be undone too.
func TestReassignAllRollsBackMovedTasksWhenAnEventFails(t *testing.T) {
	s, svc := seedReassign(t)
	before := maps(s.tasks)
	s.failEventAfter = len(s.events) + 1 // first event ok, second fails

	if _, err := svc.ReassignAll(context.Background(), actor, dto.ReassignRequest{ProjectID: 10, FromUserID: 1, ToUserID: 2}); err == nil {
		t.Fatal("expected the event failure to surface")
	}
	if !slices.Equal(maps(s.tasks), before) {
		t.Fatalf("tasks = %+v, the first move must roll back with the failure", s.tasks)
	}
}

func TestReassignAllValidatesInput(t *testing.T) {
	_, svc := seedReassign(t)
	cases := []struct {
		in   dto.ReassignRequest
		want error
	}{
		{dto.ReassignRequest{ProjectID: 0, FromUserID: 1, ToUserID: 2}, exceptions.ErrInvalidProject},
		{dto.ReassignRequest{ProjectID: 10, FromUserID: 0, ToUserID: 2}, exceptions.ErrInvalidAssignee},
		{dto.ReassignRequest{ProjectID: 10, FromUserID: 1, ToUserID: -1}, exceptions.ErrInvalidAssignee},
		{dto.ReassignRequest{ProjectID: 10, FromUserID: 1, ToUserID: 1}, exceptions.ErrSameAssignee},
	}
	for _, c := range cases {
		if _, err := svc.ReassignAll(context.Background(), actor, c.in); !errors.Is(err, c.want) {
			t.Errorf("%+v: want %v, got %v", c.in, c.want, err)
		}
	}
}

func TestEventsOfUnknownTask(t *testing.T) {
	if _, err := newService(newStore()).Events(context.Background(), 1); !errors.Is(err, exceptions.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

// maps flattens tasks into a comparable, ordered slice of "id:assignee:status".
func maps(m map[int64]entities.Task) []string {
	out := make([]string, 0, len(m))
	for _, t := range m {
		out = append(out, fmt.Sprintf("%d:%d:%s", t.ID, t.AssigneeID, t.Status))
	}
	slices.Sort(out)
	return out
}
