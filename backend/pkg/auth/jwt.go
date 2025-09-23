package auth

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTGenerator struct {
	accessSecret  []byte
	refreshSecret []byte
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

type CustomClaims struct {
	UserID    uuid.UUID `json:"user_id"`
	SessionID string    `json:"sid,omitempty"` // For session invalidation
	jwt.RegisteredClaims
}

func NewJWTGenerator(accessSecret []byte, refreshSecret []byte, accessExpiry time.Duration, refreshExpiry time.Duration) *JWTGenerator {
	return &JWTGenerator{
		accessSecret:  accessSecret,
		refreshSecret: refreshSecret,
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

// GenerateTokens creates signed token pair with enhanced security
func (j *JWTGenerator) GenerateTokens(userID uuid.UUID) (accessToken string, refreshToken string, err error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return "", "", err
	}

	accessClaims := CustomClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.accessExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "travel-planner",
			Audience:  []string{"frontend"},
		},
	}

	accessToken, err = jwt.NewWithClaims(jwt.SigningMethodHS512, accessClaims).SignedString(j.accessSecret)
	if err != nil {
		return "", "", err
	}

	refreshClaims := CustomClaims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        sessionID,
			Issuer:    "travel-planner",
			Audience:  []string{"frontend"},
		},
	}

	refreshToken, err = jwt.NewWithClaims(jwt.SigningMethodHS512, refreshClaims).SignedString(j.refreshSecret)
	return accessToken, refreshToken, err
}

// Helper for secure random session IDs
func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
