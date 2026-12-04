package main

import (
	"crypto/rand"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// The development JWT uses a fixed issuer and audience and a 15-minute lifetime.
const (
	tokenIssuer   = "team-notes-local"
	tokenAudience = "team-notes"
	tokenLifetime = 15 * time.Minute
)

// localTokens creates a development issuer and verifier using a fresh signing
// key. Restarting the service invalidates previously issued tokens.
func localTokens() (issue func(string) (string, error), verify func(string) (string, error), err error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, nil, err
	}
	issue, verify = tokenFunctions(key)
	return issue, verify, nil
}

// tokenFunctions constructs an issuer and verifier that share key. The issuer
// signs a user ID as the subject, and the verifier returns that subject from a
// valid HS256 token. Verification checks signature, issuer, audience, required
// expiration, issued-at time when present, and a nonempty subject. User existence
// and resource permissions are checked separately inside the request transaction.
func tokenFunctions(key []byte) (issue func(string) (string, error), verify func(string) (string, error)) {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithAudience(tokenAudience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	issue = func(subject string) (string, error) {
		now := time.Now()
		claims := jwt.RegisteredClaims{
			Subject: subject, Issuer: tokenIssuer, Audience: jwt.ClaimStrings{tokenAudience},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
		}
		return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	}
	verify = func(signed string) (string, error) {
		claims := jwt.RegisteredClaims{}
		_, err := parser.ParseWithClaims(signed, &claims, func(*jwt.Token) (any, error) { return key, nil })
		if err != nil {
			return "", err
		}
		if claims.Subject == "" {
			return "", errors.New("missing token subject")
		}
		return claims.Subject, nil
	}
	return issue, verify
}
