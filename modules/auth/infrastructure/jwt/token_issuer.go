// Package jwt implements the TokenIssuer port with HS256 signed JWTs.
package jwt

import (
	"errors"
	"strconv"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"

	"trust-demo/modules/auth/domain/interfaces"
)

// MinSecretLen is the shortest HMAC key accepted; shorter keys are trivial to brute-force.
const MinSecretLen = 32

type issuer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// NewTokenIssuer signs tokens with secret and makes them valid for ttl.
func NewTokenIssuer(secret []byte, ttl time.Duration) (interfaces.TokenIssuer, error) {
	if len(secret) < MinSecretLen {
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}
	return &issuer{secret: secret, ttl: ttl, now: time.Now}, nil
}

func (i *issuer) Issue(userID int64) (string, time.Time, error) {
	now := i.now()
	exp := now.Add(i.ttl)
	claims := jwtlib.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwtlib.NewNumericDate(now),
		ExpiresAt: jwtlib.NewNumericDate(exp),
	}
	token, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString(i.secret)
	return token, exp, err
}

func (i *issuer) Parse(token string) (int64, error) {
	claims := &jwtlib.RegisteredClaims{}
	// Pin the algorithm so a token cannot pick its own (including "none").
	parsed, err := jwtlib.ParseWithClaims(token, claims, func(*jwtlib.Token) (any, error) { return i.secret, nil },
		jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}),
		jwtlib.WithExpirationRequired(),
		jwtlib.WithTimeFunc(i.now))
	if err != nil || !parsed.Valid {
		return 0, errors.New("invalid token")
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid subject")
	}
	return id, nil
}
