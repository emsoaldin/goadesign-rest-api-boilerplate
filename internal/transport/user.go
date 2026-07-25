package transport

import (
	"context"
	"errors"
	"log/slog"
	"time"

	genuser "github.com/emsoaldin/goadesign-rest-api-boilerplate/gen/user"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/auth"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/domain"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/service"
	"github.com/google/uuid"
	"goa.design/goa/v3/security"
)

// UserService is the Goa transport adapter for the user service.
// It implements genuser.Service and genuser.Auther.
type UserService struct {
	users  *service.UserService
	tokens *auth.TokenManager
	log    *slog.Logger
}

// NewUserService creates the Goa user transport service.
func NewUserService(users *service.UserService, tokens *auth.TokenManager, log *slog.Logger) *UserService {
	if log == nil {
		log = slog.Default()
	}
	return &UserService{users: users, tokens: tokens, log: log}
}

// JWTAuth validates the JWT and injects identity into the context.
// Goa calls this automatically for endpoints secured with JWTSecurity.
func (s *UserService) JWTAuth(ctx context.Context, token string, scheme *security.JWTScheme) (context.Context, error) {
	claims, err := s.tokens.Validate(token)
	if err != nil {
		return ctx, genuser.MakeUnauthorized(domain.ErrInvalidToken)
	}

	if err := scheme.Validate(claims.Scopes); err != nil {
		return ctx, genuser.MakeUnauthorized(domain.ErrInvalidTokenScopes)
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return ctx, genuser.MakeUnauthorized(domain.ErrInvalidToken)
	}

	ctx = auth.WithUserID(ctx, userID)
	ctx = auth.WithEmail(ctx, claims.Email)
	ctx = auth.WithScopes(ctx, claims.Scopes)
	return ctx, nil
}

// Register implements genuser.Service.
func (s *UserService) Register(ctx context.Context, p *genuser.RegisterPayload) (*genuser.AuthResult, error) {
	user, tokens, err := s.users.Register(ctx, domain.RegisterUser{
		FirstName: p.FirstName,
		LastName:  p.LastName,
		Email:     p.Email,
		Password:  p.Password,
	})
	if err != nil {
		return nil, mapError(err)
	}
	s.log.Info("user_registered",
		slog.String("user_id", user.ID.String()),
		slog.String("email", user.Email),
	)
	return toAuthResult(user, tokens), nil
}

// Login implements genuser.Service.
func (s *UserService) Login(ctx context.Context, p *genuser.LoginPayload) (*genuser.AuthResult, error) {
	user, tokens, err := s.users.Login(ctx, domain.LoginCredentials{
		Email:    p.Email,
		Password: p.Password,
	})
	if err != nil {
		return nil, mapError(err)
	}
	s.log.Info("user_logged_in",
		slog.String("user_id", user.ID.String()),
		slog.String("email", user.Email),
	)
	return toAuthResult(user, tokens), nil
}

// Me implements genuser.Service.
func (s *UserService) Me(ctx context.Context, _ *genuser.MePayload) (*genuser.User, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, genuser.MakeUnauthorized(domain.ErrUnauthorized)
	}

	user, err := s.users.Me(ctx, userID)
	if err != nil {
		return nil, mapError(err)
	}
	return toUser(user), nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrConflict):
		return genuser.MakeConflict(errors.New("email already registered"))
	case errors.Is(err, domain.ErrInvalidCredentials):
		return genuser.MakeUnauthorized(errors.New("invalid email or password"))
	case errors.Is(err, domain.ErrNotFound):
		return genuser.MakeNotFound(errors.New("user not found"))
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrInvalidToken), errors.Is(err, domain.ErrInvalidTokenScopes):
		return genuser.MakeUnauthorized(err)
	default:
		return err
	}
}

func toAuthResult(user *domain.User, tokens *domain.AuthTokens) *genuser.AuthResult {
	return &genuser.AuthResult{
		AccessToken: tokens.AccessToken,
		TokenType:   tokens.TokenType,
		ExpiresIn:   tokens.ExpiresIn,
		User:        toUser(user),
	}
}

func toUser(user *domain.User) *genuser.User {
	return &genuser.User{
		ID:        user.ID.String(),
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// Compile-time checks.
var (
	_ genuser.Service = (*UserService)(nil)
	_ genuser.Auther  = (*UserService)(nil)
)
