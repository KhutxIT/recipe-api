package usecase

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/godgroup/recipe-api/internal/auth"
	"github.com/godgroup/recipe-api/internal/domain"
)

// AuthUsecase handles admin authentication.
type AuthUsecase struct {
	admins domain.AdminRepository
	tokens *auth.TokenManager
}

func NewAuthUsecase(admins domain.AdminRepository, tokens *auth.TokenManager) *AuthUsecase {
	return &AuthUsecase{admins: admins, tokens: tokens}
}

// LoginResult is the successful outcome of a login.
type LoginResult struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64 // seconds
}

// Login verifies the credentials and issues a JWT. Wrong username and wrong
// password both return ErrUnauthorized so callers cannot enumerate accounts.
func (u *AuthUsecase) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	if username == "" || password == "" {
		return nil, fmt.Errorf("%w: username and password are required", domain.ErrValidation)
	}

	admin, err := u.admins.GetByUsername(ctx, username)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}

	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return nil, domain.ErrUnauthorized
	}

	token, err := u.tokens.Generate(admin.ID, admin.Username)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}
	return &LoginResult{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(u.tokens.TTL().Seconds()),
	}, nil
}

// BootstrapAdmin creates the initial admin account if it does not exist yet.
// An empty password skips bootstrapping (an account may already exist).
func (u *AuthUsecase) BootstrapAdmin(ctx context.Context, username, password string) error {
	if username == "" || password == "" {
		return nil
	}
	_, err := u.admins.GetByUsername(ctx, username)
	if err == nil {
		return nil // already exists
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return u.admins.Create(ctx, &domain.AdminUser{
		Username:     username,
		PasswordHash: string(hash),
	})
}
