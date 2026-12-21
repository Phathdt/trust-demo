//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func registerBody(email string) map[string]string {
	return map[string]string{"name": "Auth User", "email": email, "password": "correct horse"}
}

func TestRegisterLoginAndMe(t *testing.T) {
	email := fmt.Sprintf("auth-%d@example.com", seq.Add(1))

	var reg tokenBody
	call(t, "POST", "/auth/register", registerBody(email), http.StatusCreated, &reg)
	if reg.AccessToken == "" || reg.TokenType != "Bearer" || reg.User.ID == 0 {
		t.Fatalf("register response: %+v", reg)
	}

	var login tokenBody
	call(t, "POST", "/auth/login", map[string]string{"email": strings.ToUpper(email), "password": "correct horse"}, http.StatusOK, &login)
	if login.User.ID != reg.User.ID {
		t.Fatalf("login user %d, want %d", login.User.ID, reg.User.ID)
	}

	var me struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
	}
	callAs(t, login.AccessToken, "GET", "/auth/me", nil, http.StatusOK, &me)
	if me.ID != reg.User.ID || me.Email != email {
		t.Fatalf("me: %+v", me)
	}
}

func TestRegisterRejectsBadInput(t *testing.T) {
	email := fmt.Sprintf("dup-%d@example.com", seq.Add(1))
	call(t, "POST", "/auth/register", registerBody(email), http.StatusCreated, nil)
	call(t, "POST", "/auth/register", registerBody(email), http.StatusConflict, nil)
	call(t, "POST", "/auth/register", map[string]string{"name": "x", "email": "e@example.com", "password": "short"}, http.StatusUnprocessableEntity, nil)
	call(t, "POST", "/auth/register", map[string]string{"name": "x", "email": "nope", "password": "correct horse"}, http.StatusUnprocessableEntity, nil)
}

func TestLoginFailuresAre401(t *testing.T) {
	email := fmt.Sprintf("login-%d@example.com", seq.Add(1))
	call(t, "POST", "/auth/register", registerBody(email), http.StatusCreated, nil)
	call(t, "POST", "/auth/login", map[string]string{"email": email, "password": "wrong password"}, http.StatusUnauthorized, nil)
	call(t, "POST", "/auth/login", map[string]string{"email": "ghost@example.com", "password": "correct horse"}, http.StatusUnauthorized, nil)
}

// Every business route must refuse a missing or bad token; /healthz and /auth/* stay public.
func TestEveryRouteRequiresAToken(t *testing.T) {
	routes := []struct{ method, path string }{
		{"GET", "/auth/me"},
		{"POST", "/users"}, {"GET", "/users"}, {"GET", "/users/1"}, {"PUT", "/users/1"}, {"DELETE", "/users/1"},
		{"POST", "/projects"}, {"GET", "/projects"}, {"GET", "/projects/1"}, {"PUT", "/projects/1"}, {"DELETE", "/projects/1"},
		{"POST", "/projects/1/members"}, {"GET", "/projects/1/members"}, {"DELETE", "/projects/1/members/1"},
		{"POST", "/tasks"}, {"POST", "/tasks/reassign"}, {"GET", "/tasks/1/events"}, {"GET", "/tasks"}, {"GET", "/tasks/1"}, {"DELETE", "/tasks/1"},
		{"PATCH", "/tasks/1/status"}, {"PATCH", "/tasks/1/assignee"},
		{"POST", "/tasks/1/comments"}, {"GET", "/tasks/1/comments"},
		{"GET", "/comments/1"}, {"PATCH", "/comments/1"}, {"DELETE", "/comments/1"},
	}
	for _, r := range routes {
		for name, token := range map[string]string{"no token": "", "garbage token": "not-a-jwt"} {
			t.Run(fmt.Sprintf("%s %s %s", r.method, r.path, name), func(t *testing.T) {
				callAs(t, token, r.method, r.path, nil, http.StatusUnauthorized, nil)
			})
		}
	}
	call(t, "GET", "/healthz", nil, http.StatusOK, nil)
}

func TestMalformedAuthorizationHeader(t *testing.T) {
	for _, h := range []string{"Basic abc", "Bearer", "Bearer ", suiteToken} {
		req, _ := http.NewRequest("GET", baseURL+"/users", nil)
		req.Header.Set("Authorization", h)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("Authorization %q: got %d, want 401", h, resp.StatusCode)
		}
	}
}
