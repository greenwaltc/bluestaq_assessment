package main

import (
	"crypto/rand"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenIssuer   = "team-notes-local"
	tokenAudience = "team-notes"
	tokenLifetime = 15 * time.Minute
)

func localTokens() (issue func(string) (string, error), verify func(string) (string, error), err error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, nil, err
	}
	issue, verify = tokenFunctions(key)
	return issue, verify, nil
}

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
