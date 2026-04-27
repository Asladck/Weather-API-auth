package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTTokenProvider struct {
	secret        []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

type tokenClaims struct {
	Role string `json:"role"`
	Type string `json:"type"`
	jwt.RegisteredClaims
}

func NewJWTTokenProvider(secret string, accessTTL, refreshTTL time.Duration) *JWTTokenProvider {
	return &JWTTokenProvider{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (p *JWTTokenProvider) GenerateAccessToken(_ context.Context, userID, role string) (string, error) {
	return p.generateToken(userID, role, "access", p.accessTTL)
}

func (p *JWTTokenProvider) GenerateRefreshToken(_ context.Context, userID, role string) (string, error) {
	return p.generateToken(userID, role, "refresh", p.refreshTTL)
}

func (p *JWTTokenProvider) ParseRefreshToken(_ context.Context, token string) (string, string, error) {
	return p.parseToken(token, "refresh")
}

func (p *JWTTokenProvider) ParseAccessToken(_ context.Context, token string) (string, string, error) {
	return p.parseToken(token, "access")
}

func (p *JWTTokenProvider) parseToken(token, expectedType string) (string, string, error) {
	claims := &tokenClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return p.secret, nil
	})
	if err != nil || !parsed.Valid {
		return "", "", errors.New("invalid token")
	}
	if claims.Type != expectedType || claims.Subject == "" {
		return "", "", errors.New("invalid token")
	}
	return claims.Subject, claims.Role, nil
}

func (p *JWTTokenProvider) generateToken(userID, role, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now().UTC()
	claims := tokenClaims{
		Role: role,
		Type: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(p.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}
