package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"weather-users-api/internal/domain"
	"weather-users-api/pkg/apperrors"
)

const restoreWindow = 15 * time.Minute

type AuthSvc struct {
	userRepo      domain.UserRepository
	tokenProvider domain.TokenProvider
	now           func() time.Time
}

func NewAuthService(userRepo domain.UserRepository, tokenProvider domain.TokenProvider) *AuthSvc {
	return &AuthSvc{
		userRepo:      userRepo,
		tokenProvider: tokenProvider,
		now:           time.Now().UTC,
	}
}

func (s *AuthSvc) Register(ctx context.Context, in domain.RegisterInput) (*domain.User, error) {
	if err := validateRegisterInput(in); err != nil {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	existing, err := s.userRepo.GetByEmailWithDeleted(ctx, email)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		return nil, fmt.Errorf("AuthSvc.Register check email: %w", err)
	}
	if err == nil {
		if existing.DeletedAt != nil {
			return nil, apperrors.Wrap(apperrors.ErrAccountRestoreRequired, "user %s is deleted", existing.ID)
		}
		return nil, apperrors.Wrap(apperrors.ErrAlreadyExists, "email %s already registered", email)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("AuthSvc.Register hash password: %w", err)
	}

	user := &domain.User{
		Name:         strings.TrimSpace(in.Name),
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user",
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		if errors.Is(err, apperrors.ErrAlreadyExists) {
			return nil, apperrors.Wrap(apperrors.ErrAlreadyExists, "email %s already registered", email)
		}
		return nil, fmt.Errorf("AuthSvc.Register create user: %w", err)
	}
	return user, nil
}

func (s *AuthSvc) Login(ctx context.Context, in domain.LoginInput) (*domain.AuthTokens, error) {
	if err := validateLoginInput(in); err != nil {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	user, err := s.userRepo.GetByEmailWithDeleted(ctx, email)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil, apperrors.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("AuthSvc.Login load user: %w", err)
	}
	if user.DeletedAt != nil {
		return nil, apperrors.ErrAccountDeleted
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		return nil, apperrors.ErrInvalidCredentials
	}

	return s.issueTokens(ctx, user.ID, user.Role)
}

func (s *AuthSvc) Refresh(ctx context.Context, refreshToken string) (*domain.AuthTokens, error) {
	userID, role, err := s.tokenProvider.ParseRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, apperrors.ErrInvalidCredentials
	}

	user, err := s.userRepo.GetByIDWithDeleted(ctx, userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil, apperrors.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("AuthSvc.Refresh load user: %w", err)
	}
	if user.DeletedAt != nil {
		return nil, apperrors.ErrAccountDeleted
	}

	if role == "" {
		role = user.Role
	}
	return s.issueTokens(ctx, user.ID, role)
}

func (s *AuthSvc) RestoreUser(ctx context.Context, userID string, isAdmin bool) error {
	user, err := s.userRepo.GetByIDWithDeleted(ctx, userID)
	if err != nil {
		return fmt.Errorf("AuthSvc.RestoreUser load user: %w", err)
	}
	if user.DeletedAt == nil {
		return apperrors.Wrap(apperrors.ErrInvalidInput, "user %s is not deleted", userID)
	}

	if !isAdmin {
		if s.now().Sub(*user.DeletedAt) > restoreWindow {
			return apperrors.ErrRestoreWindowExpired
		}
	}

	if err := s.userRepo.Restore(ctx, userID); err != nil {
		return fmt.Errorf("AuthSvc.RestoreUser restore: %w", err)
	}
	return nil
}

func (s *AuthSvc) issueTokens(ctx context.Context, userID, role string) (*domain.AuthTokens, error) {
	accessToken, err := s.tokenProvider.GenerateAccessToken(ctx, userID, role)
	if err != nil {
		return nil, fmt.Errorf("AuthSvc.issueTokens access: %w", err)
	}
	refreshToken, err := s.tokenProvider.GenerateRefreshToken(ctx, userID, role)
	if err != nil {
		return nil, fmt.Errorf("AuthSvc.issueTokens refresh: %w", err)
	}
	return &domain.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func validateRegisterInput(in domain.RegisterInput) error {
	if strings.TrimSpace(in.Name) == "" {
		return &apperrors.ValidationError{Field: "name", Message: "required"}
	}
	if strings.TrimSpace(in.Email) == "" {
		return &apperrors.ValidationError{Field: "email", Message: "required"}
	}
	if !isValidEmail(in.Email) {
		return &apperrors.ValidationError{Field: "email", Message: "invalid format"}
	}
	if len(in.Password) < 8 {
		return &apperrors.ValidationError{Field: "password", Message: "must be at least 8 chars"}
	}
	return nil
}

func validateLoginInput(in domain.LoginInput) error {
	if strings.TrimSpace(in.Email) == "" {
		return &apperrors.ValidationError{Field: "email", Message: "required"}
	}
	if strings.TrimSpace(in.Password) == "" {
		return &apperrors.ValidationError{Field: "password", Message: "required"}
	}
	return nil
}
