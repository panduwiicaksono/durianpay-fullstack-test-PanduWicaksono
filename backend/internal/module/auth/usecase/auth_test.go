package usecase

import (
	"testing"
	"time"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepo struct {
	user *entity.User
	err  error
}

func (m *mockUserRepo) GetUserByEmail(email string) (*entity.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.user, nil
}

func TestLoginSuccess(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate hash: %v", err)
	}

	repo := &mockUserRepo{
		user: &entity.User{
			ID:           "user-1",
			Email:        "cs@test.com",
			PasswordHash: string(hash),
			Role:         "cs",
		},
	}

	uc := NewAuthUsecase(repo, []byte("secret"), time.Hour)

	token, user, err := uc.Login("cs@test.com", "password")
	if err != nil {
		t.Fatalf("expected login success, got error: %v", err)
	}
	if token == "" {
		t.Fatal("expected signed token")
	}
	if user == nil || user.Role != "cs" {
		t.Fatalf("expected user role cs, got %+v", user)
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate hash: %v", err)
	}

	repo := &mockUserRepo{
		user: &entity.User{
			ID:           "user-1",
			Email:        "cs@test.com",
			PasswordHash: string(hash),
			Role:         "cs",
		},
	}

	uc := NewAuthUsecase(repo, []byte("secret"), time.Hour)

	_, _, err = uc.Login("cs@test.com", "wrong-password")
	if err == nil {
		t.Fatal("expected invalid credentials error")
	}
}
