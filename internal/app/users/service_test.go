package users_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	appauth "github.com/room-booking/internal/app/auth"
	"github.com/room-booking/internal/app/users"
	"github.com/room-booking/internal/domain"
	"github.com/room-booking/tests/mocks"
)

func newSvc(repo *mocks.UserRepository) *users.Service {
	authSvc := appauth.NewService("test-secret")
	return users.NewService(repo, authSvc)
}

// ── Register ──────────────────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	repo.On("GetByEmail", context.Background(), "alice@example.com").Return(nil, nil)
	repo.On("Create", context.Background(), mock.AnythingOfType("*domain.User")).Return(nil)

	user, err := svc.Register(context.Background(), "alice@example.com", "password123", "user")
	require.NoError(t, err)
	assert.Equal(t, "alice@example.com", user.Email)
	assert.Equal(t, "user", user.Role)
	assert.NotEqual(t, uuid.Nil, user.ID)
	// Password must be stored as hash, never plaintext
	assert.NotEqual(t, "password123", user.PasswordHash)
	assert.NotEmpty(t, user.PasswordHash)
}

func TestRegister_NormalisesEmail(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	// Uppercase and spaces should be normalised to lowercase trimmed
	repo.On("GetByEmail", context.Background(), "alice@example.com").Return(nil, nil)
	repo.On("Create", context.Background(), mock.AnythingOfType("*domain.User")).Return(nil)

	user, err := svc.Register(context.Background(), "  Alice@Example.COM  ", "password123", "user")
	require.NoError(t, err)
	assert.Equal(t, "alice@example.com", user.Email)
}

func TestRegister_EmailTaken(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	existing := &domain.User{ID: uuid.New(), Email: "alice@example.com", Role: "user"}
	repo.On("GetByEmail", context.Background(), "alice@example.com").Return(existing, nil)

	_, err := svc.Register(context.Background(), "alice@example.com", "password123", "user")
	assert.ErrorIs(t, err, domain.ErrEmailTaken)
}

func TestRegister_PasswordTooShort(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	_, err := svc.Register(context.Background(), "alice@example.com", "short", "user")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestRegister_EmptyEmail(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	_, err := svc.Register(context.Background(), "", "password123", "user")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestRegister_InvalidEmailFormat(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	_, err := svc.Register(context.Background(), "notanemail", "password123", "user")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestRegister_InvalidRole(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	_, err := svc.Register(context.Background(), "alice@example.com", "password123", "superadmin")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestRegister_AdminRole(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	repo.On("GetByEmail", context.Background(), "admin@example.com").Return(nil, nil)
	repo.On("Create", context.Background(), mock.AnythingOfType("*domain.User")).Return(nil)

	user, err := svc.Register(context.Background(), "admin@example.com", "password123", "admin")
	require.NoError(t, err)
	assert.Equal(t, "admin", user.Role)
}

func TestRegister_PasswordIsHashed(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	repo.On("GetByEmail", context.Background(), "alice@example.com").Return(nil, nil)
	repo.On("Create", context.Background(), mock.AnythingOfType("*domain.User")).Return(nil)

	user, err := svc.Register(context.Background(), "alice@example.com", "password123", "user")
	require.NoError(t, err)
	// bcrypt hash must verify correctly against original password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("password123"))
	assert.NoError(t, err)
}

// ── Login ─────────────────────────────────────────────────────────────────────

func TestLogin_Success(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	existing := &domain.User{
		ID:           uuid.New(),
		Email:        "alice@example.com",
		Role:         "user",
		PasswordHash: string(hash),
	}
	repo.On("GetByEmail", context.Background(), "alice@example.com").Return(existing, nil)

	token, err := svc.Login(context.Background(), "alice@example.com", "password123")
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	existing := &domain.User{
		ID:           uuid.New(),
		Email:        "alice@example.com",
		Role:         "user",
		PasswordHash: string(hash),
	}
	repo.On("GetByEmail", context.Background(), "alice@example.com").Return(existing, nil)

	_, err := svc.Login(context.Background(), "alice@example.com", "wrongpassword")
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestLogin_UserNotFound(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	repo.On("GetByEmail", context.Background(), "nobody@example.com").Return(nil, nil)

	_, err := svc.Login(context.Background(), "nobody@example.com", "password123")
	// Must return the same error as wrong password to prevent user enumeration
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestLogin_NormalisesEmail(t *testing.T) {
	repo := new(mocks.UserRepository)
	svc := newSvc(repo)

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	existing := &domain.User{
		ID:           uuid.New(),
		Email:        "alice@example.com",
		Role:         "user",
		PasswordHash: string(hash),
	}
	// Service normalises email before lookup
	repo.On("GetByEmail", context.Background(), "alice@example.com").Return(existing, nil)

	token, err := svc.Login(context.Background(), "  Alice@Example.COM  ", "password123")
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestLogin_TokenContainsCorrectClaims(t *testing.T) {
	repo := new(mocks.UserRepository)
	authSvc := appauth.NewService("test-secret")
	svc := users.NewService(repo, authSvc)

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	userID := uuid.New()
	existing := &domain.User{
		ID:           userID,
		Email:        "alice@example.com",
		Role:         "user",
		PasswordHash: string(hash),
	}
	repo.On("GetByEmail", context.Background(), "alice@example.com").Return(existing, nil)

	tokenStr, err := svc.Login(context.Background(), "alice@example.com", "password123")
	require.NoError(t, err)

	// Parse and verify claims
	parsedID, parsedRole, err := authSvc.ParseToken(tokenStr)
	require.NoError(t, err)
	assert.Equal(t, userID, parsedID)
	assert.Equal(t, "user", parsedRole)
}
