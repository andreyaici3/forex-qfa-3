package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/andreyaici3/forex-qfa-3/internal/auth/model"
	"github.com/google/uuid"
)

type mockUserRepository struct {
	users map[string]*model.User
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users: make(map[string]*model.User),
	}
}

func (r *mockUserRepository) Create(
	ctx context.Context,
	user *model.User,
) error {
	r.users[user.Email] = user
	return nil
}

func (r *mockUserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*model.User, error) {
	return r.users[email], nil
}

func (r *mockUserRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.User, error) {
	return nil, nil
}

func TestRegisterSuccess(t *testing.T) {
	repo := newMockUserRepository()
	authService := NewAuthService(repo)

	input := RegisterInput{
		Name:     "Andrey",
		Email:    "andrey@example.com",
		Password: "SecurePassword123!",
	}

	user, err := authService.Register(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Role != model.RoleMember {
		t.Fatalf("expected role member, got %s", user.Role)
	}

	if user.PasswordHash == input.Password {
		t.Fatal("password must be hashed")
	}

	if user.Email != input.Email {
		t.Fatalf("expected email %s, got %s", input.Email, user.Email)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	repo := newMockUserRepository()

	repo.users["andrey@example.com"] = &model.User{
		Email: "andrey@example.com",
	}

	authService := NewAuthService(repo)

	_, err := authService.Register(context.Background(), RegisterInput{
		Name:     "Andrey",
		Email:    "andrey@example.com",
		Password: "SecurePassword123!",
	})

	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}
}

func TestRegisterInvalidEmail(t *testing.T) {
	repo := newMockUserRepository()
	authService := NewAuthService(repo)

	_, err := authService.Register(context.Background(), RegisterInput{
		Name:     "Andrey",
		Email:    "invalid-email",
		Password: "SecurePassword123!",
	})

	if !errors.Is(err, ErrEmailInvalid) {
		t.Fatalf("expected ErrEmailInvalid, got %v", err)
	}
}

func TestRegisterNameTooLong(t *testing.T) {
	repo := newMockUserRepository()
	authService := NewAuthService(repo)

	_, err := authService.Register(context.Background(), RegisterInput{
		Name:     strings.Repeat("a", 101),
		Email:    "andrey@example.com",
		Password: "SecurePassword123!",
	})

	if !errors.Is(err, ErrNameTooLong) {
		t.Fatalf("expected ErrNameTooLong, got %v", err)
	}
}

func TestRegisterShortPassword(t *testing.T) {
	repo := newMockUserRepository()
	authService := NewAuthService(repo)

	_, err := authService.Register(context.Background(), RegisterInput{
		Name:     "Andrey",
		Email:    "andrey@example.com",
		Password: "short12",
	})

	if !errors.Is(err, ErrPasswordTooShort) {
		t.Fatalf("expected ErrPasswordTooShort, got %v", err)
	}
}

func TestRegisterPasswordAtMinimumLength(t *testing.T) {
	repo := newMockUserRepository()
	authService := NewAuthService(repo)

	user, err := authService.Register(context.Background(), RegisterInput{
		Name:     "Andrey",
		Email:    "andrey@example.com",
		Password: "12345678",
	})
	if err != nil {
		t.Fatalf("expected 8-character password to be accepted, got %v", err)
	}

	if user.PasswordHash == "" {
		t.Fatal("expected password to be hashed")
	}
}

func TestLoginSuccess(t *testing.T) {
	repo := newMockUserRepository()

	password := "SecurePassword123!"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo.users["andrey@example.com"] = &model.User{
		Name:         "Andrey",
		Email:        "andrey@example.com",
		PasswordHash: hash,
		Role:         model.RoleMember,
	}

	authService := NewAuthService(repo)

	user, err := authService.Login(context.Background(), LoginInput{
		Email:    "ANDREY@example.com",
		Password: password,
	})

	if err != nil {
		t.Fatalf("expected login success, got %v", err)
	}

	if user.Email != "andrey@example.com" {
		t.Fatalf("unexpected email: %s", user.Email)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	repo := newMockUserRepository()
	authService := NewAuthService(repo)

	_, err := authService.Login(context.Background(), LoginInput{
		Email:    "unknown@example.com",
		Password: "WrongPassword123!",
	})

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	repo := newMockUserRepository()

	hash, err := hashPassword("SecurePassword123!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo.users["andrey@example.com"] = &model.User{
		Email:        "andrey@example.com",
		PasswordHash: hash,
	}

	authService := NewAuthService(repo)

	_, err = authService.Login(context.Background(), LoginInput{
		Email:    "andrey@example.com",
		Password: "WrongPassword123!",
	})

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}
