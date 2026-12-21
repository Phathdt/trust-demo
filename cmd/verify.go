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

	var created struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
	}
	taskPath := func() string { return fmt.Sprintf("/tasks/%d", created.ID) }
	steps := []struct {
		name string
		run  func() error
	}{
		{"healthz", func() error { return call("GET", "/healthz", nil, 200, nil) }},
		{"create task", func() error { return call("POST", "/tasks", map[string]string{"title": "verify me"}, 201, &created) }},
		{"blank title rejected", func() error { return call("POST", "/tasks", map[string]string{"title": "  "}, 422, nil) }},
		{"update status", func() error {
			return call("PATCH", taskPath()+"/status", map[string]string{"status": "done"}, 200, &created)
		}},
		{"bad status rejected", func() error {
			return call("PATCH", taskPath()+"/status", map[string]string{"status": "nope"}, 422, nil)
		}},
		{"get task", func() error { return call("GET", taskPath(), nil, 200, nil) }},
		{"delete task", func() error { return call("DELETE", taskPath(), nil, 204, nil) }},
		{"deleted task is 404", func() error { return call("GET", taskPath(), nil, 404, nil) }},
	}
	for _, s := range steps {
		if err := s.run(); err != nil {
			return fmt.Errorf("FAIL %s: %w", s.name, err)
		}
		fmt.Println("ok  ", s.name)
	}
	if created.Status != "done" {
		return fmt.Errorf("FAIL status after update = %q, want done", created.Status)
	}
	return nil
}
