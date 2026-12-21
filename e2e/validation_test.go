//go:build e2e

package e2e

import (
	"net/http"
	"strings"
	"testing"
)

type validationBody struct {
	Error  string `json:"error"`
	Fields []struct {
		Field string `json:"field"`
		Rule  string `json:"rule"`
	} `json:"fields"`
}

// A request that breaks `validate` rules is refused with 422 and names every failing field.
func TestValidationReportsEveryBadField(t *testing.T) {
	var v validationBody
	call(t, "POST", "/users", map[string]string{"name": "", "email": ""}, http.StatusUnprocessableEntity, &v)
	if v.Error != "validation failed" {
		t.Fatalf("error = %q", v.Error)
	}
	got := map[string]string{}
	for _, f := range v.Fields {
		got[f.Field] = f.Rule
	}
	if got["name"] != "required" || got["email"] != "required" || len(got) != 2 {
		t.Fatalf("fields = %v, want name=required and email=required", got)
	}
}

func TestValidationOnEveryBodyEndpoint(t *testing.T) {
	long := strings.Repeat("x", 2001)
	cases := []struct {
		method, path string
		body         any
	}{
		{"POST", "/auth/register", map[string]string{"name": "", "email": "a@b.co", "password": "correct horse"}},
		{"POST", "/auth/login", map[string]string{"email": "a@b.co"}},
		{"POST", "/projects", map[string]string{"name": ""}},
		{"PUT", "/projects/1", map[string]string{"name": ""}},
		{"POST", "/projects/1/members", map[string]int64{"user_id": -1}},
		{"PUT", "/users/1", map[string]string{"name": "x", "email": ""}},
		{"POST", "/projects", map[string]string{"name": "p", "description": strings.Repeat("d", 2001)}},
		{"PUT", "/projects/1", map[string]string{"name": "p", "description": strings.Repeat("d", 2001)}},
		{"POST", "/tasks", map[string]any{"project_id": 1, "assignee_id": 1, "title": strings.Repeat("t", 201)}},
		{"POST", "/tasks", map[string]any{"project_id": -1, "assignee_id": 1, "title": "x"}},
		{"PATCH", "/tasks/1/status", map[string]string{"status": "nope"}},
		{"PATCH", "/tasks/1/assignee", map[string]int64{"assignee_id": -5}},
		{"POST", "/tasks/1/comments", map[string]any{"author_id": 1, "body": long}},
		{"PATCH", "/comments/1", map[string]string{"body": long}},
	}
	for _, c := range cases {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			var v validationBody
			call(t, c.method, c.path, c.body, http.StatusUnprocessableEntity, &v)
			if v.Error != "validation failed" || len(v.Fields) == 0 {
				t.Fatalf("response lacks validation details: %+v", v)
			}
		})
	}
}

// Malformed JSON is still a 400, not a validation error.
func TestMalformedJSONIsBadRequest(t *testing.T) {
	req, _ := http.NewRequest("POST", baseURL+"/users", strings.NewReader("{not json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+suiteToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", resp.StatusCode)
	}
}
