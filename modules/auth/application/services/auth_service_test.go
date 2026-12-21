package services_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"trust-demo/modules/auth/application/dto"
	"trust-demo/modules/auth/application/services"
	"trust-demo/modules/auth/domain/entities"
	"trust-demo/modules/auth/domain/exceptions"
	"trust-demo/modules/auth/domain/interfaces"
)

type memRepo struct {
	byEmail map[string]entities.Account
	nextID  int64
}

func newMemRepo() *memRepo { return &memRepo{byEmail: map[string]entities.Account{}, nextID: 1} }

func (r *memRepo) Register(_ context.Context, name, email, hash string) (entities.Account, error) {
	if _, ok := r.byEmail[email]; ok {
		return entities.Account{}, exceptions.ErrEmailTaken
	}
	a := entities.Account{ID: r.nextID, Name: name, Email: email, PasswordHash: hash}
	r.nextID++
	r.byEmail[email] = a
	return a, nil
}

func (r *memRepo) GetByEmail(_ context.Context, email string) (entities.Account, error) {
	if a, ok := r.byEmail[email]; ok {
		return a, nil
	}
	return entities.Account{}, exceptions.ErrInvalidCredentials
}

func (r *memRepo) Get(_ context.Context, id int64) (entities.Account, error) {
	for _, a := range r.byEmail {
		if a.ID == id {
			return a, nil
		}
	}
	return entities.Account{}, exceptions.ErrInvalidCredentials
}

// prefixHasher is reversible on purpose: the service only needs to see Hash and Verify agree.
type prefixHasher struct{}

func (prefixHasher) Hash(p string) (string, error) { return "hash:" + p, nil }
func (prefixHasher) Verify(h, p string) bool       { return h == "hash:"+p }

type idTokens struct{}

func (idTokens) Issue(id int64) (string, time.Time, error) {
	return "tok-" + strconv.FormatInt(id, 10), time.Unix(0, 0), nil
}

func (idTokens) Parse(t string) (int64, error) {
	if !strings.HasPrefix(t, "tok-") {
		return 0, errors.New("bad")
	}
	return strconv.ParseInt(strings.TrimPrefix(t, "tok-"), 10, 64)
}

func newService(t *testing.T) interfaces.AuthService {
	t.Helper()
	svc, err := services.NewAuthService(newMemRepo(), prefixHasher{}, idTokens{})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func TestRegisterValidatesAndNormalizes(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	out, err := svc.Register(ctx, dto.RegisterRequest{Name: "  Ada ", Email: " ADA@Example.com ", Password: "correct horse"})
	if err != nil || out.User.Name != "Ada" || out.User.Email != "ada@example.com" || out.AccessToken == "" || out.TokenType != "Bearer" {
		t.Fatalf("register: %+v, %v", out, err)
	}

	cases := []struct {
		name string
		in   dto.RegisterRequest
		want error
	}{
		{"blank name", dto.RegisterRequest{Name: " ", Email: "a@b.co", Password: "longenough"}, exceptions.ErrInvalidName},
		{"bad email", dto.RegisterRequest{Name: "x", Email: "nope", Password: "longenough"}, exceptions.ErrInvalidEmail},
		{"short password", dto.RegisterRequest{Name: "x", Email: "a@b.co", Password: "short"}, exceptions.ErrWeakPassword},
		{"too long password", dto.RegisterRequest{Name: "x", Email: "a@b.co", Password: strings.Repeat("p", 73)}, exceptions.ErrWeakPassword},
		{"duplicate email", dto.RegisterRequest{Name: "x", Email: "ada@example.com", Password: "longenough"}, exceptions.ErrEmailTaken},
	}
	for _, c := range cases {
		if _, err := svc.Register(ctx, c.in); !errors.Is(err, c.want) {
			t.Errorf("%s: want %v, got %v", c.name, c.want, err)
		}
	}
}

func TestLoginFailuresAreIndistinguishable(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()
	if _, err := svc.Register(ctx, dto.RegisterRequest{Name: "Ada", Email: "ada@example.com", Password: "correct horse"}); err != nil {
		t.Fatal(err)
	}

	if out, err := svc.Login(ctx, dto.LoginRequest{Email: "ADA@example.com", Password: "correct horse"}); err != nil || out.AccessToken == "" {
		t.Fatalf("login: %+v, %v", out, err)
	}
	for name, in := range map[string]dto.LoginRequest{
		"wrong password": {Email: "ada@example.com", Password: "wrong"},
		"unknown email":  {Email: "ghost@example.com", Password: "correct horse"},
		"malformed":      {Email: "not-an-email", Password: "x"},
	} {
		if _, err := svc.Login(ctx, in); !errors.Is(err, exceptions.ErrInvalidCredentials) {
			t.Errorf("%s: want ErrInvalidCredentials, got %v", name, err)
		}
	}
}

func TestAuthenticateAndMe(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()
	out, err := svc.Register(ctx, dto.RegisterRequest{Name: "Ada", Email: "ada@example.com", Password: "correct horse"})
	if err != nil {
		t.Fatal(err)
	}
	id, err := svc.Authenticate(out.AccessToken)
	if err != nil || id != out.User.ID {
		t.Fatalf("authenticate: %d, %v", id, err)
	}
	if _, err := svc.Authenticate("garbage"); !errors.Is(err, exceptions.ErrUnauthorized) {
		t.Fatalf("garbage token: want ErrUnauthorized, got %v", err)
	}
	if me, err := svc.Me(ctx, id); err != nil || me.Email != "ada@example.com" {
		t.Fatalf("me: %+v, %v", me, err)
	}
}
