package service

import (
	"context"

	authRepository "github.com/andreyaici3/forex-qfa-3/internal/auth/repository"
	"github.com/google/uuid"
)

// UserExistsAdapter adapts a user repository to the subscription service's
// UserUseCase without the subscription package importing the auth service.
type UserExistsAdapter struct {
	users authRepository.UserRepository
}

// NewUserExistsAdapter builds a UserExistsAdapter from a user repository.
func NewUserExistsAdapter(users authRepository.UserRepository) *UserExistsAdapter {
	return &UserExistsAdapter{users: users}
}

// FindByID reports whether a user with the given ID exists.
func (a *UserExistsAdapter) FindByID(ctx context.Context, id uuid.UUID) (bool, error) {
	user, err := a.users.FindByID(ctx, id)
	if err != nil {
		return false, err
	}

	return user != nil, nil
}

