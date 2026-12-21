//go:build e2e

// Package e2e drives the real application over HTTP against a throwaway Postgres.
// One database and one server are shared by every test, so each test creates its own data
// (unique emails, its own project) instead of relying on a clean slate.
package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"trust-demo/cmd"
	"trust-demo/internal/testdb"
)

var baseURL string

func TestMain(m *testing.M) { os.Exit(run(m)) }

func run(m *testing.M) int {
	ctx := context.Background()
	pool, stop, err := testdb.Start(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer stop()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	app := cmd.NewApp(pool)
	go func() { _ = app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	defer func() {
		sctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		_ = app.ShutdownWithContext(sctx)
	}()
	baseURL = "http://" + ln.Addr().String()

	if err := waitReady(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

func waitReady() error {
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(baseURL + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("server at %s did not become ready", baseURL)
}

// call sends a JSON request, asserts the status code and optionally decodes the response.
func call(t *testing.T, method, path string, body any, want int, out any) {
	t.Helper()
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		payload = b
	}
	req, err := http.NewRequestWithContext(context.Background(), method, baseURL+path, bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != want {
		t.Fatalf("%s %s: got %d, want %d", method, path, resp.StatusCode, want)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("%s %s: decode: %v", method, path, err)
		}
	}
}

type idBody struct {
	ID int64 `json:"id"`
}

type taskBody struct {
	ID         int64  `json:"id"`
	ProjectID  int64  `json:"project_id"`
	AssigneeID int64  `json:"assignee_id"`
	Status     string `json:"status"`
}

var seq atomic.Int64

func newUser(t *testing.T, name string) idBody {
	t.Helper()
	var u idBody
	email := fmt.Sprintf("%s-%d@example.com", name, seq.Add(1))
	call(t, "POST", "/users", map[string]string{"name": name, "email": email}, http.StatusCreated, &u)
	return u
}

func newProject(t *testing.T) idBody {
	t.Helper()
	var p idBody
	call(t, "POST", "/projects", map[string]string{"name": fmt.Sprintf("project-%d", seq.Add(1))}, http.StatusCreated, &p)
	return p
}

func addMember(t *testing.T, p, u idBody) {
	t.Helper()
	call(t, "POST", fmt.Sprintf("/projects/%d/members", p.ID), map[string]int64{"user_id": u.ID}, http.StatusCreated, nil)
}

func newTask(t *testing.T, p, assignee idBody) taskBody {
	t.Helper()
	var task taskBody
	call(t, "POST", "/tasks", map[string]any{"project_id": p.ID, "assignee_id": assignee.ID, "title": "write it"}, http.StatusCreated, &task)
	return task
}

func TestHealthz(t *testing.T) {
	call(t, "GET", "/healthz", nil, http.StatusOK, nil)
}

func TestUsers(t *testing.T) {
	u := newUser(t, "ada")
	path := fmt.Sprintf("/users/%d", u.ID)

	call(t, "POST", "/users", map[string]string{"name": "X", "email": "nope"}, http.StatusUnprocessableEntity, nil)
	call(t, "POST", "/users", map[string]string{"name": " ", "email": "x@example.com"}, http.StatusUnprocessableEntity, nil)

	var got struct {
		Email string `json:"email"`
	}
	call(t, "GET", path, nil, http.StatusOK, &got)
	// Emails are unique case-insensitively.
	call(t, "POST", "/users", map[string]string{"name": "Dup", "email": "  " + strings.ToUpper(got.Email) + " "}, http.StatusConflict, nil)

	other := newUser(t, "grace")
	var otherBody struct {
		Email string `json:"email"`
	}
	call(t, "GET", fmt.Sprintf("/users/%d", other.ID), nil, http.StatusOK, &otherBody)
	call(t, "PUT", path, map[string]string{"name": "Ada L.", "email": otherBody.Email}, http.StatusConflict, nil)
	call(t, "PUT", path, map[string]string{"name": "Ada L.", "email": fmt.Sprintf("renamed-%d@example.com", seq.Add(1))}, http.StatusOK, nil)

	call(t, "DELETE", path, nil, http.StatusNoContent, nil)
	call(t, "GET", path, nil, http.StatusNotFound, nil)
	call(t, "GET", "/users/abc", nil, http.StatusBadRequest, nil)
}

func TestProjectsAndMembers(t *testing.T) {
	p := newProject(t)
	path := fmt.Sprintf("/projects/%d", p.ID)
	alice := newUser(t, "alice")

	call(t, "POST", "/projects", map[string]string{"name": "  "}, http.StatusUnprocessableEntity, nil)
	call(t, "PUT", path, map[string]string{"name": "renamed"}, http.StatusOK, nil)
	call(t, "GET", path, nil, http.StatusOK, nil)

	addMember(t, p, alice)
	addMember(t, p, alice) // idempotent
	call(t, "POST", path+"/members", map[string]int64{"user_id": alice.ID + 1_000_000}, http.StatusUnprocessableEntity, nil)
	call(t, "POST", path+"/members", map[string]int64{"user_id": 0}, http.StatusUnprocessableEntity, nil)

	var members []struct {
		UserID int64 `json:"user_id"`
	}
	call(t, "GET", path+"/members", nil, http.StatusOK, &members)
	if len(members) != 1 || members[0].UserID != alice.ID {
		t.Fatalf("want only alice, got %+v", members)
	}
	call(t, "GET", "/projects/999999999/members", nil, http.StatusNotFound, nil)

	memberPath := fmt.Sprintf("%s/members/%d", path, alice.ID)
	call(t, "DELETE", memberPath, nil, http.StatusNoContent, nil)
	call(t, "DELETE", memberPath, nil, http.StatusNotFound, nil)
}

func TestTaskCreationRules(t *testing.T) {
	p, alice, bob := newProject(t), newUser(t, "alice"), newUser(t, "bob")
	addMember(t, p, alice)

	task := newTask(t, p, alice)
	if task.ProjectID != p.ID || task.AssigneeID != alice.ID || task.Status != "todo" {
		t.Fatalf("unexpected task %+v", task)
	}

	call(t, "POST", "/tasks", map[string]any{"project_id": p.ID, "assignee_id": bob.ID, "title": "x"}, http.StatusUnprocessableEntity, nil) // not a member
	call(t, "POST", "/tasks", map[string]any{"project_id": p.ID, "title": "x"}, http.StatusUnprocessableEntity, nil)                        // assignee required
	call(t, "POST", "/tasks", map[string]any{"assignee_id": alice.ID, "title": "x"}, http.StatusUnprocessableEntity, nil)                   // project required
	call(t, "POST", "/tasks", map[string]any{"project_id": p.ID + 1_000_000, "assignee_id": alice.ID, "title": "x"}, http.StatusUnprocessableEntity, nil)
	call(t, "POST", "/tasks", map[string]any{"project_id": p.ID, "assignee_id": alice.ID, "title": " "}, http.StatusUnprocessableEntity, nil)

	var listed []idBody
	call(t, "GET", fmt.Sprintf("/tasks?project_id=%d", p.ID), nil, http.StatusOK, &listed)
	if len(listed) != 1 || listed[0].ID != task.ID {
		t.Fatalf("want exactly task %d, got %+v", task.ID, listed)
	}
	call(t, "GET", "/tasks?project_id=abc", nil, http.StatusBadRequest, nil)
}

func TestTaskStatusAndReassignment(t *testing.T) {
	p, alice, bob := newProject(t), newUser(t, "alice"), newUser(t, "bob")
	addMember(t, p, alice)
	task := newTask(t, p, alice)
	path := fmt.Sprintf("/tasks/%d", task.ID)

	call(t, "PATCH", path+"/status", map[string]string{"status": "done"}, http.StatusOK, &task)
	call(t, "PATCH", path+"/status", map[string]string{"status": "nope"}, http.StatusUnprocessableEntity, nil)

	// Reassignment is limited to members of the task's project and keeps the status.
	call(t, "PATCH", path+"/assignee", map[string]int64{"assignee_id": bob.ID}, http.StatusUnprocessableEntity, nil)
	addMember(t, p, bob)
	call(t, "PATCH", path+"/assignee", map[string]int64{"assignee_id": bob.ID}, http.StatusOK, &task)
	if task.AssigneeID != bob.ID || task.Status != "done" {
		t.Fatalf("got %+v, want assignee %d and status kept", task, bob.ID)
	}
	call(t, "PATCH", path+"/assignee", map[string]int64{"assignee_id": 0}, http.StatusUnprocessableEntity, nil)
	call(t, "PATCH", fmt.Sprintf("/tasks/%d/assignee", task.ID+1_000_000), map[string]int64{"assignee_id": bob.ID}, http.StatusNotFound, nil)

	call(t, "DELETE", path, nil, http.StatusNoContent, nil)
	call(t, "GET", path, nil, http.StatusNotFound, nil)
}

func TestReferentialRules(t *testing.T) {
	p, alice := newProject(t), newUser(t, "alice")
	addMember(t, p, alice)
	task := newTask(t, p, alice)
	memberPath := fmt.Sprintf("/projects/%d/members/%d", p.ID, alice.ID)

	// While a task is assigned, neither the membership nor the user can go away.
	call(t, "DELETE", memberPath, nil, http.StatusConflict, nil)
	call(t, "DELETE", fmt.Sprintf("/users/%d", alice.ID), nil, http.StatusConflict, nil)

	call(t, "DELETE", fmt.Sprintf("/tasks/%d", task.ID), nil, http.StatusNoContent, nil)
	call(t, "DELETE", memberPath, nil, http.StatusNoContent, nil)
	call(t, "DELETE", fmt.Sprintf("/users/%d", alice.ID), nil, http.StatusNoContent, nil)
}

func TestDeletingProjectCascadesToTasks(t *testing.T) {
	p, bob := newProject(t), newUser(t, "bob")
	addMember(t, p, bob)
	task := newTask(t, p, bob)

	call(t, "DELETE", fmt.Sprintf("/projects/%d", p.ID), nil, http.StatusNoContent, nil)
	call(t, "GET", fmt.Sprintf("/projects/%d", p.ID), nil, http.StatusNotFound, nil)
	call(t, "GET", fmt.Sprintf("/tasks/%d", task.ID), nil, http.StatusNotFound, nil)
	// With the project gone, the user is free to be deleted again.
	call(t, "DELETE", fmt.Sprintf("/users/%d", bob.ID), nil, http.StatusNoContent, nil)
}
