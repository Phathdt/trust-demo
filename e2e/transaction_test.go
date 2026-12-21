//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"testing"
)

type eventBody struct {
	Kind    string `json:"kind"`
	From    string `json:"from"`
	To      string `json:"to"`
	ActorID *int64 `json:"actor_id"`
}

func taskEvents(t *testing.T, taskID int64) []eventBody {
	t.Helper()
	var evs []eventBody
	call(t, "GET", fmt.Sprintf("/tasks/%d/events", taskID), nil, http.StatusOK, &evs)
	return evs
}

func suiteUserID(t *testing.T) int64 {
	t.Helper()
	var me idBody
	call(t, "GET", "/auth/me", nil, http.StatusOK, &me)
	return me.ID
}

// Each task write commits together with its event, and the event names the authenticated caller.
func TestTaskChangesWriteEventsInTheSameTransaction(t *testing.T) {
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	p := newProject(t)
	addMember(t, p, alice)
	addMember(t, p, bob)
	task := newTask(t, p, alice)

	call(t, "PATCH", fmt.Sprintf("/tasks/%d/status", task.ID), map[string]string{"status": "doing"}, http.StatusOK, nil)
	call(t, "PATCH", fmt.Sprintf("/tasks/%d/status", task.ID), map[string]string{"status": "doing"}, http.StatusOK, nil) // no-op
	call(t, "PATCH", fmt.Sprintf("/tasks/%d/assignee", task.ID), map[string]int64{"assignee_id": bob.ID}, http.StatusOK, nil)

	evs := taskEvents(t, task.ID)
	want := []eventBody{
		{Kind: "created", To: fmt.Sprint(alice.ID)},
		{Kind: "status_changed", From: "todo", To: "doing"},
		{Kind: "assigned", From: fmt.Sprint(alice.ID), To: fmt.Sprint(bob.ID)},
	}
	if len(evs) != len(want) {
		t.Fatalf("events = %+v, want %d entries (the repeated status must not log)", evs, len(want))
	}
	me := suiteUserID(t)
	for i, w := range want {
		g := evs[i]
		if g.Kind != w.Kind || g.From != w.From || g.To != w.To || g.ActorID == nil || *g.ActorID != me {
			t.Errorf("event %d = %+v, want %+v by user %d", i, g, w, me)
		}
	}
	call(t, "GET", "/tasks/999999/events", nil, http.StatusNotFound, nil)
}

// A failed write must not leave an event behind, and a failed event must not leave a change.
func TestFailedTaskWriteLeavesNoEvent(t *testing.T) {
	alice, outsider := newUser(t, "alice"), newUser(t, "outsider")
	p := newProject(t)
	addMember(t, p, alice)
	task := newTask(t, p, alice)

	call(t, "PATCH", fmt.Sprintf("/tasks/%d/assignee", task.ID), map[string]int64{"assignee_id": outsider.ID}, http.StatusUnprocessableEntity, nil)
	if n := len(taskEvents(t, task.ID)); n != 1 {
		t.Fatalf("got %d events, want only the created one", n)
	}
	var got taskBody
	call(t, "GET", fmt.Sprintf("/tasks/%d", task.ID), nil, http.StatusOK, &got)
	if got.AssigneeID != alice.ID {
		t.Fatalf("assignee = %d, want it unchanged (%d)", got.AssigneeID, alice.ID)
	}
}

func TestReassignAllMovesTasksAtomically(t *testing.T) {
	alice, bob, carol := newUser(t, "alice"), newUser(t, "bob"), newUser(t, "carol")
	p := newProject(t)
	for _, u := range []idBody{alice, bob, carol} {
		addMember(t, p, u)
	}
	t1, t2, other := newTask(t, p, alice), newTask(t, p, alice), newTask(t, p, carol)

	var out struct {
		Reassigned int        `json:"reassigned"`
		Tasks      []taskBody `json:"tasks"`
	}
	call(t, "POST", "/tasks/reassign", map[string]int64{"project_id": p.ID, "from_user_id": alice.ID, "to_user_id": bob.ID}, http.StatusOK, &out)
	if out.Reassigned != 2 || len(out.Tasks) != 2 {
		t.Fatalf("response = %+v", out)
	}
	for _, id := range []int64{t1.ID, t2.ID} {
		var got taskBody
		call(t, "GET", fmt.Sprintf("/tasks/%d", id), nil, http.StatusOK, &got)
		if got.AssigneeID != bob.ID {
			t.Errorf("task %d assignee = %d, want bob %d", id, got.AssigneeID, bob.ID)
		}
		evs := taskEvents(t, id)
		if last := evs[len(evs)-1]; last.Kind != "assigned" || last.To != fmt.Sprint(bob.ID) {
			t.Errorf("task %d last event = %+v", id, last)
		}
	}
	var untouched taskBody
	call(t, "GET", fmt.Sprintf("/tasks/%d", other.ID), nil, http.StatusOK, &untouched)
	if untouched.AssigneeID != carol.ID || len(taskEvents(t, other.ID)) != 1 {
		t.Fatalf("carol's task was touched: %+v", untouched)
	}

	// Nothing left to move is not an error.
	call(t, "POST", "/tasks/reassign", map[string]int64{"project_id": p.ID, "from_user_id": alice.ID, "to_user_id": bob.ID}, http.StatusOK, &out)
	if out.Reassigned != 0 {
		t.Fatalf("second run moved %d tasks", out.Reassigned)
	}
}

// The target is not in the project, so no task may move and no event may be written.
func TestReassignAllRollsBackWhenTargetIsNotAMember(t *testing.T) {
	alice, bob, outsider := newUser(t, "alice"), newUser(t, "bob"), newUser(t, "outsider")
	p := newProject(t)
	addMember(t, p, alice)
	addMember(t, p, bob)
	t1, t2 := newTask(t, p, alice), newTask(t, p, alice)

	call(t, "POST", "/tasks/reassign", map[string]int64{"project_id": p.ID, "from_user_id": alice.ID, "to_user_id": outsider.ID}, http.StatusUnprocessableEntity, nil)
	for _, id := range []int64{t1.ID, t2.ID} {
		var got taskBody
		call(t, "GET", fmt.Sprintf("/tasks/%d", id), nil, http.StatusOK, &got)
		if got.AssigneeID != alice.ID || len(taskEvents(t, id)) != 1 {
			t.Errorf("task %d changed despite the failure: %+v", id, got)
		}
	}
	call(t, "POST", "/tasks/reassign", map[string]int64{"project_id": p.ID, "from_user_id": alice.ID, "to_user_id": alice.ID}, http.StatusUnprocessableEntity, nil)
}

func TestCreateProjectWithMembersIsAtomic(t *testing.T) {
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	name := fmt.Sprintf("atomic-%d", seq.Add(1))

	var created struct {
		ID      int64 `json:"id"`
		Members []struct {
			UserID int64 `json:"user_id"`
		} `json:"members"`
	}
	call(t, "POST", "/projects", map[string]any{"name": name, "member_ids": []int64{alice.ID, bob.ID, alice.ID}}, http.StatusCreated, &created)
	if len(created.Members) != 2 {
		t.Fatalf("members = %+v, want alice and bob once each", created.Members)
	}
	var listed []struct {
		UserID int64 `json:"user_id"`
	}
	call(t, "GET", fmt.Sprintf("/projects/%d/members", created.ID), nil, http.StatusOK, &listed)
	if len(listed) != 2 {
		t.Fatalf("stored members = %+v", listed)
	}

	// One missing user: the project must not exist afterwards.
	failName := fmt.Sprintf("rolled-back-%d", seq.Add(1))
	call(t, "POST", "/projects", map[string]any{"name": failName, "member_ids": []int64{alice.ID, bob.ID + 1_000_000}}, http.StatusUnprocessableEntity, nil)
	var all []struct {
		Name string `json:"name"`
	}
	call(t, "GET", "/projects", nil, http.StatusOK, &all)
	for _, p := range all {
		if p.Name == failName {
			t.Fatalf("project %q exists although its member list failed", failName)
		}
	}
	call(t, "POST", "/projects", map[string]any{"name": "x", "member_ids": []int64{0}}, http.StatusUnprocessableEntity, nil)
}

// An actor who is deleted stays in the history as null, and their token stops working.
func TestDeletedActorBecomesNullInHistory(t *testing.T) {
	assignee := newUser(t, "assignee")
	p := newProject(t)
	addMember(t, p, assignee)

	var reg tokenBody
	call(t, "POST", "/auth/register", registerBody(fmt.Sprintf("actor-%d@example.com", seq.Add(1))), http.StatusCreated, &reg)
	var task taskBody
	callAs(t, reg.AccessToken, "POST", "/tasks", map[string]any{"project_id": p.ID, "assignee_id": assignee.ID, "title": "by actor"}, http.StatusCreated, &task)

	call(t, "DELETE", fmt.Sprintf("/users/%d", reg.User.ID), nil, http.StatusNoContent, nil)

	evs := taskEvents(t, task.ID)
	if len(evs) != 1 || evs[0].ActorID != nil {
		t.Fatalf("events = %+v, want one event with a null actor", evs)
	}
	// The deleted user's token still verifies, but the write cannot name an actor that is gone.
	callAs(t, reg.AccessToken, "POST", "/tasks", map[string]any{"project_id": p.ID, "assignee_id": assignee.ID, "title": "ghost"}, http.StatusUnauthorized, nil)
}
