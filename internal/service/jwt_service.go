package service

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTService handles JWT token generation and validation
type JWTService interface {
	GenerateWorkerToken(workerID string) (string, error)
	GenerateUserToken(userID string, role string) (string, error)
	ValidateWorkerToken(tokenString string) (*WorkerClaims, error)
	ValidateUserToken(tokenString string) (*UserClaims, error)
}

// WorkerClaims represents the JWT claims for a worker
type WorkerClaims struct {
	WorkerID string `json:"worker_id"`
	Type     string `json:"type"` // "worker"
	jwt.RegisteredClaims
}

// UserClaims represents the JWT claims for a user
type UserClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	Type   string `json:"type"` // "user"
	jwt.RegisteredClaims
}

type jwtService struct {
	secret     []byte
	expiration time.Duration
}

// NewJWTService creates a new JWT service
func NewJWTService(secret string, expirationHours int) JWTService {
	return &jwtService{
		secret:     []byte(secret),
		expiration: time.Duration(expirationHours) * time.Hour,
	}
}

// GenerateWorkerToken generates a JWT token for a worker
func (s *jwtService) GenerateWorkerToken(workerID string) (string, error) {
	claims := WorkerClaims{
		WorkerID: workerID,
		Type:     "worker",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// GenerateUserToken generates a JWT token for a user
func (s *jwtService) GenerateUserToken(userID string, role string) (string, error) {
	claims := UserClaims{
		UserID: userID,
		Role:   role,
		Type:   "user",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateWorkerToken validates a JWT token and returns the worker claims
func (s *jwtService) ValidateWorkerToken(tokenString string) (*WorkerClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &WorkerClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.secret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*WorkerClaims); ok && token.Valid {
		// Verify token type
		if claims.Type != "worker" {
			return nil, fmt.Errorf("invalid token type: expected worker, got %s", claims.Type)
		}
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// ValidateUserToken validates a JWT token and returns the user claims
func (s *jwtService) ValidateUserToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.secret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		// Verify token type
		if claims.Type != "user" {
			return nil, fmt.Errorf("invalid token type: expected user, got %s", claims.Type)
		}
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}
