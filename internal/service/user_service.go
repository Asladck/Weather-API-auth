package service

import (
	"context"
	"fmt"

	"weather-users-api/internal/domain"
	"weather-users-api/pkg/apperrors"
)

type UserSvc struct {
	repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) *UserSvc {
	return &UserSvc{repo: repo}
}

func (s *UserSvc) Create(ctx context.Context, in domain.CreateUserInput) (*domain.User, error) {
	if err := validateCreateUser(in); err != nil {
		return nil, err
	}

	u := &domain.User{
		Name:  in.Name,
		Email: in.Email,
	}

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, fmt.Errorf("UserSvc.Create: %w", err)
	}
	return u, nil
}

func (s *UserSvc) GetByID(ctx context.Context, id string) (*domain.User, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("UserSvc.GetByID: %w", err)
	}
	return u, nil
}

func (s *UserSvc) List(ctx context.Context) ([]*domain.User, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("UserSvc.List: %w", err)
	}
	if users == nil {
		users = []*domain.User{}
	}
	return users, nil
}

func (s *UserSvc) Update(ctx context.Context, id string, in domain.UpdateUserInput) (*domain.User, error) {
	if err := validateUpdateUser(in); err != nil {
		return nil, err
	}

	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("UserSvc.Update: %w", err)
	}
	if u.DeletedAt != nil {
		return nil, apperrors.ErrUserDeleted
	}

	u.Name = in.Name
	u.Email = in.Email

	if err := s.repo.Update(ctx, u); err != nil {
		return nil, fmt.Errorf("UserSvc.Update: %w", err)
	}
	return u, nil
}

func (s *UserSvc) Delete(ctx context.Context, id string) error {
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return fmt.Errorf("UserSvc.Delete: %w", err)
	}
	return nil
}

func validateCreateUser(in domain.CreateUserInput) error {
	if in.Name == "" {
		return &apperrors.ValidationError{Field: "name", Message: "required"}
	}
	if len(in.Name) > 100 {
		return &apperrors.ValidationError{Field: "name", Message: "must be ≤100 characters"}
	}
	if in.Email == "" {
		return &apperrors.ValidationError{Field: "email", Message: "required"}
	}
	if !isValidEmail(in.Email) {
		return &apperrors.ValidationError{Field: "email", Message: "invalid format"}
	}
	return nil
}

func validateUpdateUser(in domain.UpdateUserInput) error {
	return validateCreateUser(domain.CreateUserInput(in))
}

func isValidEmail(e string) bool {
	at := false
	for _, ch := range e {
		if ch == '@' {
			at = true
		}
	}
	return at && len(e) >= 3
}
