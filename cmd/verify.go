package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/urfave/cli/v3"
)

func verifyCmd() *cli.Command {
	return &cli.Command{
		Name:   "verify",
		Usage:  "smoke-test a running server end to end",
		Flags:  []cli.Flag{&cli.StringFlag{Name: "base-url", Value: "http://localhost:3000", Sources: cli.EnvVars("BASE_URL")}},
		Action: verifyAction,
	}
}

type idBody struct {
	ID int64 `json:"id"`
}

// verifyAction is the runtime-verification layer: it drives the real server and DB over HTTP.
// It leaves no data behind when every step passes.
func verifyAction(ctx context.Context, cmd *cli.Command) error {
	base := strings.TrimRight(cmd.String("base-url"), "/")
	client := &http.Client{Timeout: 5 * time.Second}

	call := func(method, path string, body any, want int, out any) error {
		var payload []byte
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				return err
			}
			payload = b
		}
		req, err := http.NewRequestWithContext(ctx, method, base+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != want {
			return fmt.Errorf("%s %s: got %d, want %d", method, path, resp.StatusCode, want)
		}
		if out != nil {
			return json.NewDecoder(resp.Body).Decode(out)
		}
		return nil
	}
	// Emails are unique per run so repeated runs never collide.
	stamp := time.Now().UnixNano()
	emailA, emailB := fmt.Sprintf("verify-%d-a@example.com", stamp), fmt.Sprintf("verify-%d-b@example.com", stamp)

	var (
		alice, bob        idBody
		project           idBody
		task, cascadeTask struct {
			ID         int64  `json:"id"`
			AssigneeID int64  `json:"assignee_id"`
			Status     string `json:"status"`
		}
		members []struct {
			UserID int64 `json:"user_id"`
		}
		listed []idBody
	)
	userPath := func(u idBody) string { return fmt.Sprintf("/users/%d", u.ID) }
	projectPath := func() string { return fmt.Sprintf("/projects/%d", project.ID) }
	memberPath := func(u idBody) string { return fmt.Sprintf("%s/members/%d", projectPath(), u.ID) }
	taskPath := func(t int64) string { return fmt.Sprintf("/tasks/%d", t) }
	newTask := func(assignee int64) map[string]any {
		return map[string]any{"project_id": project.ID, "assignee_id": assignee, "title": "verify me"}
	}

	// Steps run in order and each evaluates its arguments when it runs, so ids created by
	// earlier steps are available. The first failure stops the run.
	var failed error
	step := func(name, method, path string, body any, want int, out any) {
		if failed != nil {
			return
		}
		if err := call(method, path, body, want, out); err != nil {
			failed = fmt.Errorf("FAIL %s: %w", name, err)
			return
		}
		fmt.Println("ok  ", name)
	}
	check := func(name string, fn func() error) {
		if failed != nil {
			return
		}
		if err := fn(); err != nil {
			failed = fmt.Errorf("FAIL %s: %w", name, err)
			return
		}
		fmt.Println("ok  ", name)
	}

	step("healthz", "GET", "/healthz", nil, 200, nil)

	// users
	step("create user alice", "POST", "/users", map[string]string{"name": "Alice", "email": emailA}, 201, &alice)
	step("create user bob", "POST", "/users", map[string]string{"name": "Bob", "email": emailB}, 201, &bob)
	step("invalid email rejected", "POST", "/users", map[string]string{"name": "X", "email": "nope"}, 422, nil)
	step("duplicate email is 409", "POST", "/users", map[string]string{"name": "Dup", "email": strings.ToUpper(emailA)}, 409, nil)
	step("get user", "GET", userPath(alice), nil, 200, nil)

	// projects
	step("create project", "POST", "/projects", map[string]string{"name": "verify project", "description": "demo"}, 201, &project)
	step("blank project name rejected", "POST", "/projects", map[string]string{"name": "  "}, 422, nil)
	step("rename project", "PUT", projectPath(), map[string]string{"name": "renamed"}, 200, nil)

	// membership
	step("add alice to project", "POST", projectPath()+"/members", map[string]int64{"user_id": alice.ID}, 201, nil)
	step("add alice again is idempotent", "POST", projectPath()+"/members", map[string]int64{"user_id": alice.ID}, 201, nil)
	step("add unknown user rejected", "POST", projectPath()+"/members", map[string]int64{"user_id": alice.ID + 1_000_000}, 422, nil)
	step("list members", "GET", projectPath()+"/members", nil, 200, &members)
	check("only alice is a member", func() error {
		if len(members) != 1 || members[0].UserID != alice.ID {
			return fmt.Errorf("want only alice, got %+v", members)
		}
		return nil
	})
	step("members of unknown project is 404", "GET", "/projects/999999999/members", nil, 404, nil)

	// tasks: 1 project, n tasks, each assigned to exactly one member
	step("create task assigned to alice", "POST", "/tasks", newTask(alice.ID), 201, &task)
	step("assignee must be a project member", "POST", "/tasks", newTask(bob.ID), 422, nil)
	step("assignee is required", "POST", "/tasks", map[string]any{"project_id": project.ID, "title": "x"}, 422, nil)
	step("project is required", "POST", "/tasks", map[string]any{"assignee_id": alice.ID, "title": "x"}, 422, nil)
	step("unknown project rejected", "POST", "/tasks", map[string]any{"project_id": project.ID + 1_000_000, "assignee_id": alice.ID, "title": "x"}, 422, nil)
	step("blank title rejected", "POST", "/tasks", map[string]any{"project_id": project.ID, "assignee_id": alice.ID, "title": " "}, 422, nil)
	step("list tasks by project", "GET", fmt.Sprintf("/tasks?project_id=%d", project.ID), nil, 200, &listed)
	check("only the new task is listed", func() error {
		if len(listed) != 1 || listed[0].ID != task.ID {
			return fmt.Errorf("want exactly task %d, got %+v", task.ID, listed)
		}
		return nil
	})
	step("update status", "PATCH", taskPath(task.ID)+"/status", map[string]string{"status": "done"}, 200, &task)
	step("bad status rejected", "PATCH", taskPath(task.ID)+"/status", map[string]string{"status": "nope"}, 422, nil)
	check("task keeps status and assignee", func() error {
		if task.Status != "done" || task.AssigneeID != alice.ID {
			return fmt.Errorf("got %+v, want status done and assignee %d", task, alice.ID)
		}
		return nil
	})

	// reassignment: still limited to members of the task's project
	step("reassign to non-member rejected", "PATCH", taskPath(task.ID)+"/assignee", map[string]int64{"assignee_id": bob.ID}, 422, nil)
	step("add bob to project", "POST", projectPath()+"/members", map[string]int64{"user_id": bob.ID}, 201, nil)
	step("reassign task to bob", "PATCH", taskPath(task.ID)+"/assignee", map[string]int64{"assignee_id": bob.ID}, 200, &task)
	check("task is now bob's", func() error {
		if task.AssigneeID != bob.ID || task.Status != "done" {
			return fmt.Errorf("got %+v, want assignee %d and status kept", task, bob.ID)
		}
		return nil
	})
	step("reassign back to alice", "PATCH", taskPath(task.ID)+"/assignee", map[string]int64{"assignee_id": alice.ID}, 200, &task)
	step("invalid assignee_id rejected", "PATCH", taskPath(task.ID)+"/assignee", map[string]int64{"assignee_id": 0}, 422, nil)
	step("reassign unknown task is 404", "PATCH", taskPath(task.ID+1_000_000)+"/assignee", map[string]int64{"assignee_id": alice.ID}, 404, nil)
	check("task is alice's again", func() error {
		if task.AssigneeID != alice.ID {
			return fmt.Errorf("got assignee %d, want %d", task.AssigneeID, alice.ID)
		}
		return nil
	})

	// referential rules
	step("cannot remove member with tasks", "DELETE", memberPath(alice), nil, 409, nil)
	step("cannot delete user with tasks", "DELETE", userPath(alice), nil, 409, nil)
	step("delete task", "DELETE", taskPath(task.ID), nil, 204, nil)
	step("deleted task is 404", "GET", taskPath(task.ID), nil, 404, nil)
	step("remove alice from project", "DELETE", memberPath(alice), nil, 204, nil)
	step("remove alice twice is 404", "DELETE", memberPath(alice), nil, 404, nil)

	// cascade: deleting a project deletes its tasks
	step("add bob to project", "POST", projectPath()+"/members", map[string]int64{"user_id": bob.ID}, 201, nil)
	step("create task assigned to bob", "POST", "/tasks", newTask(bob.ID), 201, &cascadeTask)
	step("delete project", "DELETE", projectPath(), nil, 204, nil)
	step("deleted project is 404", "GET", projectPath(), nil, 404, nil)
	step("project delete cascades to tasks", "GET", taskPath(cascadeTask.ID), nil, 404, nil)

	// cleanup
	step("delete alice", "DELETE", userPath(alice), nil, 204, nil)
	step("delete bob", "DELETE", userPath(bob), nil, 204, nil)
	step("deleted user is 404", "GET", userPath(bob), nil, 404, nil)
	return failed
}
