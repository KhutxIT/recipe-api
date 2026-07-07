package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/godgroup/recipe-api/internal/auth"
	"github.com/godgroup/recipe-api/internal/domain"
)

func newTokenManager() *auth.TokenManager {
	return auth.NewTokenManager("test-secret", time.Hour)
}

func adminWithPassword(t *testing.T, password string) *domain.AdminUser {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	return &domain.AdminUser{ID: 1, Username: "admin", PasswordHash: string(hash)}
}

func TestLogin_Success(t *testing.T) {
	admin := adminWithPassword(t, "s3cret")
	repo := &mockAdminRepo{
		getByUsernameFn: func(_ context.Context, username string) (*domain.AdminUser, error) {
			assert.Equal(t, "admin", username)
			return admin, nil
		},
	}
	tm := newTokenManager()
	u := NewAuthUsecase(repo, tm)

	res, err := u.Login(context.Background(), "admin", "s3cret")
	require.NoError(t, err)
	assert.Equal(t, "Bearer", res.TokenType)
	assert.Equal(t, int64(3600), res.ExpiresIn)

	// Issued token must verify and carry the username.
	username, err := tm.Verify(res.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, "admin", username)
}

func TestLogin_WrongPassword(t *testing.T) {
	admin := adminWithPassword(t, "s3cret")
	repo := &mockAdminRepo{
		getByUsernameFn: func(_ context.Context, _ string) (*domain.AdminUser, error) {
			return admin, nil
		},
	}
	u := NewAuthUsecase(repo, newTokenManager())

	_, err := u.Login(context.Background(), "admin", "wrong")
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

func TestLogin_UnknownUser(t *testing.T) {
	repo := &mockAdminRepo{
		getByUsernameFn: func(_ context.Context, _ string) (*domain.AdminUser, error) {
			return nil, domain.ErrNotFound
		},
	}
	u := NewAuthUsecase(repo, newTokenManager())

	_, err := u.Login(context.Background(), "ghost", "whatever")
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

func TestLogin_MissingFields(t *testing.T) {
	u := NewAuthUsecase(&mockAdminRepo{}, newTokenManager())
	_, err := u.Login(context.Background(), "", "")
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestBootstrapAdmin_CreatesWhenMissing(t *testing.T) {
	var created *domain.AdminUser
	repo := &mockAdminRepo{
		getByUsernameFn: func(_ context.Context, _ string) (*domain.AdminUser, error) {
			return nil, domain.ErrNotFound
		},
		createFn: func(_ context.Context, u *domain.AdminUser) error {
			created = u
			return nil
		},
	}
	u := NewAuthUsecase(repo, newTokenManager())

	require.NoError(t, u.BootstrapAdmin(context.Background(), "admin", "s3cret"))
	require.NotNil(t, created)
	assert.Equal(t, "admin", created.Username)
	// Stored hash must be bcrypt, not plaintext.
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(created.PasswordHash), []byte("s3cret")))
}

func TestBootstrapAdmin_SkipsWhenExists(t *testing.T) {
	repo := &mockAdminRepo{
		getByUsernameFn: func(_ context.Context, _ string) (*domain.AdminUser, error) {
			return &domain.AdminUser{ID: 1, Username: "admin"}, nil
		},
		createFn: func(_ context.Context, _ *domain.AdminUser) error {
			t.Fatal("create must not be called when admin exists")
			return nil
		},
	}
	u := NewAuthUsecase(repo, newTokenManager())
	assert.NoError(t, u.BootstrapAdmin(context.Background(), "admin", "s3cret"))
}

func TestTokenManager_RejectsExpired(t *testing.T) {
	tm := auth.NewTokenManager("test-secret", -time.Minute) // already expired
	token, err := tm.Generate(1, "admin")
	require.NoError(t, err)

	_, err = tm.Verify(token)
	assert.Error(t, err)
}

func TestTokenManager_RejectsWrongSecret(t *testing.T) {
	token, err := auth.NewTokenManager("secret-a", time.Hour).Generate(1, "admin")
	require.NoError(t, err)

	_, err = auth.NewTokenManager("secret-b", time.Hour).Verify(token)
	assert.Error(t, err)
}
