package jwt

import (
	"strings"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

var secret = []byte(strings.Repeat("s", 32))

func newIssuer(t *testing.T, ttl time.Duration) *issuer {
	t.Helper()
	i, err := NewTokenIssuer(secret, ttl)
	if err != nil {
		t.Fatal(err)
	}
	return i.(*issuer)
}

func TestIssueThenParse(t *testing.T) {
	i := newIssuer(t, time.Hour)
	tok, exp, err := i.Issue(42)
	if err != nil || !exp.After(time.Now()) {
		t.Fatalf("issue: %v, %v", exp, err)
	}
	if id, err := i.Parse(tok); err != nil || id != 42 {
		t.Fatalf("parse: %d, %v", id, err)
	}
}

func TestRejectsBadTokens(t *testing.T) {
	i := newIssuer(t, time.Hour)
	valid, _, _ := i.Issue(1)

	expired := newIssuer(t, time.Hour)
	expired.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	old, _, _ := expired.Issue(1)

	other, _ := NewTokenIssuer([]byte(strings.Repeat("x", 32)), time.Hour)
	foreign, _, _ := other.Issue(1)

	none, _ := jwtlib.NewWithClaims(jwtlib.SigningMethodNone, jwtlib.RegisteredClaims{
		Subject: "1", ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(jwtlib.UnsafeAllowNoneSignatureType)

	noExp, _ := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, jwtlib.RegisteredClaims{Subject: "1"}).SignedString(secret)

	for name, tok := range map[string]string{
		"empty":            "",
		"garbage":          "not.a.jwt",
		"tampered payload": valid[:len(valid)-2] + "xx",
		"expired":          old,
		"wrong key":        foreign,
		"alg none":         none,
		"no expiry":        noExp,
	} {
		if id, err := i.Parse(tok); err == nil {
			t.Errorf("%s: accepted as user %d", name, id)
		}
	}
}

func TestShortSecretRejected(t *testing.T) {
	if _, err := NewTokenIssuer([]byte("short"), time.Hour); err == nil {
		t.Fatal("expected error for short secret")
	}
}
