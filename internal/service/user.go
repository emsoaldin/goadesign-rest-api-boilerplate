package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/auth"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/domain"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/port"
	"github.com/google/uuid"
)

// UserService contains user-related business logic.
type UserService struct {
	store  port.Store
	hasher *auth.PasswordHasher
	tokens *auth.TokenManager
}

// NewUserService creates a UserService.
func NewUserService(store port.Store, hasher *auth.PasswordHasher, tokens *auth.TokenManager) *UserService {
	return &UserService{
		store:  store,
		hasher: hasher,
		tokens: tokens,
	}
}

// Register creates a new user and returns tokens plus the user profile.
func (s *UserService) Register(ctx context.Context, in domain.RegisterUser) (*domain.User, *domain.AuthTokens, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))

	existing, err := s.store.Users().FindByEmail(ctx, email)
	if err != nil && err != domain.ErrNotFound {
		return nil, nil, fmt.Errorf("check existing user: %w", err)
	}
	if existing != nil {
		return nil, nil, domain.ErrConflict
	}

	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, nil, err
	}

	now := time.Now().UTC()
	user := &domain.User{
		ID:           uuid.New(),
		FirstName:    strings.TrimSpace(in.FirstName),
		LastName:     strings.TrimSpace(in.LastName),
		Email:        email,
		PasswordHash: hash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.store.Users().Create(ctx, user); err != nil {
		return nil, nil, err
	}

	tokens, err := s.issueTokens(user)
	if err != nil {
		return nil, nil, err
	}
	return user, tokens, nil
}

// Login validates credentials and returns tokens plus the user profile.
func (s *UserService) Login(ctx context.Context, in domain.LoginCredentials) (*domain.User, *domain.AuthTokens, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))

	user, err := s.store.Users().FindByEmail(ctx, email)
	if err != nil {
		if err == domain.ErrNotFound {
			return nil, nil, domain.ErrInvalidCredentials
		}
		return nil, nil, fmt.Errorf("find user: %w", err)
	}

	if !s.hasher.Compare(user.PasswordHash, in.Password) {
		return nil, nil, domain.ErrInvalidCredentials
	}

	tokens, err := s.issueTokens(user)
	if err != nil {
		return nil, nil, err
	}
	return user, tokens, nil
}

// Me returns the user identified by id.
func (s *UserService) Me(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := s.store.Users().FindByID(ctx, id)
	if err != nil {
		if err == domain.ErrNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("find user: %w", err)
	}
	return user, nil
}

func (s *UserService) issueTokens(user *domain.User) (*domain.AuthTokens, error) {
	token, expiresIn, err := s.tokens.Generate(user)
	if err != nil {
		return nil, err
	}
	return &domain.AuthTokens{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
	}, nil
}
