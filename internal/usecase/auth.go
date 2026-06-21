package usecase

import (
	"context"
	"errors"
	"strings"

	"taskforge/internal/domain"
	"taskforge/internal/ports"
	"taskforge/internal/security"
)

type AuthService struct {
	users  ports.UserRepository
	hashes security.PasswordHasher
	tokens security.TokenManager
}

type RegisterInput struct {
	Email    string
	Password string
	Name     string
}

type AuthResult struct {
	User  domain.User `json:"user"`
	Token string      `json:"token"`
}

func NewAuthService(users ports.UserRepository, hashes security.PasswordHasher, tokens security.TokenManager) AuthService {
	return AuthService{users: users, hashes: hashes, tokens: tokens}
}

func (s AuthService) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	email := domain.NormalizeEmail(input.Email)
	name := strings.TrimSpace(input.Name)
	if email == "" || len(input.Password) < 8 || name == "" {
		return AuthResult{}, domain.ErrInvalidInput
	}

	hash, err := s.hashes.Hash(input.Password)
	if err != nil {
		return AuthResult{}, err
	}
	user, err := s.users.Create(ctx, domain.User{
		Email:        email,
		PasswordHash: hash,
		Name:         name,
	})
	if err != nil {
		return AuthResult{}, err
	}
	token, err := s.tokens.Issue(user.ID)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: user, Token: token}, nil
}

func (s AuthService) Login(ctx context.Context, email string, password string) (AuthResult, error) {
	user, err := s.users.FindByEmail(ctx, domain.NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return AuthResult{}, domain.ErrUnauthorized
		}
		return AuthResult{}, err
	}
	if err := s.hashes.Compare(user.PasswordHash, password); err != nil {
		return AuthResult{}, domain.ErrUnauthorized
	}
	token, err := s.tokens.Issue(user.ID)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: user, Token: token}, nil
}
