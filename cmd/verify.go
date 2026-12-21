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

// verifyAction is the runtime-verification layer: it drives the real server and DB over HTTP.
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

	var project struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	var task struct {
		ID        int64  `json:"id"`
		ProjectID int64  `json:"project_id"`
		Status    string `json:"status"`
	}
	var listed []struct {
		ID int64 `json:"id"`
	}
	projectPath := func() string { return fmt.Sprintf("/projects/%d", project.ID) }
	taskPath := func() string { return fmt.Sprintf("/tasks/%d", task.ID) }
	steps := []struct {
		name string
		run  func() error
	}{
		{"healthz", func() error { return call("GET", "/healthz", nil, 200, nil) }},

		{"create project", func() error {
			return call("POST", "/projects", map[string]string{"name": "verify project", "description": "demo"}, 201, &project)
		}},
		{"blank project name rejected", func() error { return call("POST", "/projects", map[string]string{"name": "  "}, 422, nil) }},
		{"rename project", func() error {
			return call("PUT", projectPath(), map[string]string{"name": "renamed", "description": ""}, 200, &project)
		}},
		{"get project", func() error { return call("GET", projectPath(), nil, 200, nil) }},

		{"create task in project", func() error {
			return call("POST", "/tasks", map[string]any{"project_id": project.ID, "title": "verify me"}, 201, &task)
		}},
		{"blank title rejected", func() error {
			return call("POST", "/tasks", map[string]any{"project_id": project.ID, "title": "  "}, 422, nil)
		}},
		{"task without project rejected", func() error { return call("POST", "/tasks", map[string]any{"title": "orphan"}, 422, nil) }},
		{"task with unknown project rejected", func() error {
			return call("POST", "/tasks", map[string]any{"project_id": project.ID + 1_000_000, "title": "orphan"}, 422, nil)
		}},
		{"list tasks by project", func() error {
			if err := call("GET", fmt.Sprintf("/tasks?project_id=%d", project.ID), nil, 200, &listed); err != nil {
				return err
			}
			if len(listed) != 1 || listed[0].ID != task.ID {
				return fmt.Errorf("want exactly task %d, got %+v", task.ID, listed)
			}
			return nil
		}},
		{"update status", func() error {
			return call("PATCH", taskPath()+"/status", map[string]string{"status": "done"}, 200, &task)
		}},
		{"bad status rejected", func() error {
			return call("PATCH", taskPath()+"/status", map[string]string{"status": "nope"}, 422, nil)
		}},
		{"get task", func() error { return call("GET", taskPath(), nil, 200, nil) }},

		{"delete project", func() error { return call("DELETE", projectPath(), nil, 204, nil) }},
		{"deleted project is 404", func() error { return call("GET", projectPath(), nil, 404, nil) }},
		{"project delete cascades to task", func() error { return call("GET", taskPath(), nil, 404, nil) }},
	}
	for _, s := range steps {
		if err := s.run(); err != nil {
			return fmt.Errorf("FAIL %s: %w", s.name, err)
		}
		fmt.Println("ok  ", s.name)
	}
	if task.Status != "done" {
		return fmt.Errorf("FAIL status after update = %q, want done", task.Status)
	}
	return nil
}
