package auth_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/room-booking/internal/app/auth"
)

func TestDummyLogin_Admin(t *testing.T) {
	svc := auth.NewService("test-secret")
	token, err := svc.DummyLogin(context.Background(), "admin")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	userID, role, err := svc.ParseToken(token)
	require.NoError(t, err)
	assert.Equal(t, "admin", role)
	assert.Equal(t, auth.AdminUserID, userID)
}

func TestDummyLogin_User(t *testing.T) {
	svc := auth.NewService("test-secret")
	token, err := svc.DummyLogin(context.Background(), "user")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	userID, role, err := svc.ParseToken(token)
	require.NoError(t, err)
	assert.Equal(t, "user", role)
	assert.Equal(t, auth.RegularUserID, userID)
}

func TestDummyLogin_InvalidRole(t *testing.T) {
	svc := auth.NewService("test-secret")
	_, err := svc.DummyLogin(context.Background(), "superadmin")
	assert.Error(t, err)
}

func TestParseToken_InvalidToken(t *testing.T) {
	svc := auth.NewService("test-secret")
	_, _, err := svc.ParseToken("not.a.valid.token")
	assert.Error(t, err)
}

func TestParseToken_WrongSecret(t *testing.T) {
	svc1 := auth.NewService("secret-one")
	svc2 := auth.NewService("secret-two")

	token, err := svc1.DummyLogin(context.Background(), "admin")
	require.NoError(t, err)

	_, _, err = svc2.ParseToken(token)
	assert.Error(t, err)
}

func TestParseToken_EmptyToken(t *testing.T) {
	svc := auth.NewService("test-secret")
	_, _, err := svc.ParseToken("")
	assert.Error(t, err)
}
