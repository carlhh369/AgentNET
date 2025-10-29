package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/google/uuid"
)

// AuthService handles user authentication and registration
type AuthService interface {
	RegisterUser(ctx context.Context, request *UserRegistrationRequest) (*UserRegistrationResponse, error)
	LoginUser(ctx context.Context, request *UserLoginRequest) (*UserLoginResponse, error)
}

// UserRegistrationRequest represents a user registration request
type UserRegistrationRequest struct {
	AccountID string `json:"account_id" binding:"required"`
	Role      string `json:"role,omitempty"` // Optional, defaults to "user"
}

// UserRegistrationResponse represents a user registration response
type UserRegistrationResponse struct {
	UserID       string    `json:"user_id"`
	Token        string    `json:"token"`
	Role         string    `json:"role"`
	RegisteredAt time.Time `json:"registered_at"`
}

// UserLoginRequest represents a user login request
type UserLoginRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// UserLoginResponse represents a user login response
type UserLoginResponse struct {
	UserID string `json:"user_id"`
	Token  string `json:"token"`
	Role   string `json:"role"`
}

type authService struct {
	userRepo   domain.UserRepository
	jwtService JWTService
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo domain.UserRepository, jwtService JWTService) AuthService {
	return &authService{
		userRepo:   userRepo,
		jwtService: jwtService,
	}
}

// RegisterUser registers a new user
func (s *authService) RegisterUser(ctx context.Context, request *UserRegistrationRequest) (*UserRegistrationResponse, error) {
	// Generate unique user ID
	userID := uuid.New().String()

	// Set default role if not provided
	role := request.Role
	if role == "" {
		role = string(domain.UserRoleUser)
	}

	// Validate role
	if role != string(domain.UserRoleAdmin) && role != string(domain.UserRoleUser) {
		return nil, fmt.Errorf("invalid role: %s", role)
	}

	// Create user entity
	now := time.Now()
	user := &domain.User{
		ID:        userID,
		AccountID: request.AccountID,
		Role:      domain.UserRole(role),
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Save user to database
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate JWT token
	token, err := s.jwtService.GenerateUserToken(userID, role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Return registration response
	response := &UserRegistrationResponse{
		UserID:       userID,
		Token:        token,
		Role:         role,
		RegisteredAt: now,
	}

	return response, nil
}

// LoginUser authenticates a user and returns a token
func (s *authService) LoginUser(ctx context.Context, request *UserLoginRequest) (*UserLoginResponse, error) {
	// Find user by ID
	user, err := s.userRepo.FindByID(ctx, request.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Generate JWT token
	token, err := s.jwtService.GenerateUserToken(user.ID, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Return login response
	response := &UserLoginResponse{
		UserID: user.ID,
		Token:  token,
		Role:   string(user.Role),
	}

	return response, nil
}
