package test

import (
	"net/http"
	"testing"

	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogin_Success(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/api/v1/auth/login", model.LoginRequest{
		Username: "admin",
		Password: "admin123",
	}, "")
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body := parseBody[model.LoginResponse](t, resp)
	assert.Empty(t, body.Errors)
	assert.NotEmpty(t, body.Data.AccessToken)
	assert.NotEmpty(t, body.Data.RefreshToken)
	assert.Equal(t, "admin", body.Data.User.Username)
}

func TestLogin_WrongPassword(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/api/v1/auth/login", model.LoginRequest{
		Username: "admin",
		Password: "wrong_password",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	body := parseBody[any](t, resp)
	assert.NotEmpty(t, body.Errors)
}

func TestLogin_UserNotFound(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/api/v1/auth/login", model.LoginRequest{
		Username: "notexist_user",
		Password: "password",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestLogin_ValidationError(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/api/v1/auth/login", model.LoginRequest{
		Username: "",
		Password: "pw",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestMe_Success(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/auth/me", nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body := parseBody[model.UserResponse](t, resp)
	assert.Equal(t, "admin", body.Data.Username)
	assert.NotEmpty(t, body.Data.Roles)
}

func TestMe_Unauthorized(t *testing.T) {
	resp := doRequest(t, http.MethodGet, "/api/v1/auth/me", nil, "invalid_token")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestMe_NoToken(t *testing.T) {
	resp := doRequest(t, http.MethodGet, "/api/v1/auth/me", nil, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestRefreshToken_Success(t *testing.T) {
	loginResp := doRequest(t, http.MethodPost, "/api/v1/auth/login", model.LoginRequest{
		Username: "admin", Password: "admin123",
	}, "")
	require.Equal(t, http.StatusOK, loginResp.StatusCode)
	loginBody := parseBody[model.LoginResponse](t, loginResp)
	refreshToken := loginBody.Data.RefreshToken

	resp := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", model.RefreshTokenRequest{
		RefreshToken: refreshToken,
	}, "")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body := parseBody[model.LoginResponse](t, resp)
	assert.NotEmpty(t, body.Data.AccessToken)
}

func TestRefreshToken_Invalid(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", model.RefreshTokenRequest{
		RefreshToken: "invalid-refresh-token",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestChangePassword_Success(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodPut, "/api/v1/auth/change-password", model.ChangePasswordRequest{
		OldPassword:     "admin123",
		NewPassword:     "admin123new",
		ConfirmPassword: "admin123new",
	}, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	token2 := loginAs(t, "admin", "admin123new")
	resp2 := doRequest(t, http.MethodPut, "/api/v1/auth/change-password", model.ChangePasswordRequest{
		OldPassword:     "admin123new",
		NewPassword:     "admin123",
		ConfirmPassword: "admin123",
	}, token2)
	assert.Equal(t, http.StatusOK, resp2.StatusCode)
}

func TestGetSessions_Success(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/auth/sessions", nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body := parseBody[[]model.SessionResponse](t, resp)
	assert.GreaterOrEqual(t, len(body.Data), 1)
}

func TestLogout_Success(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/auth/logout", nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	resp2 := doRequest(t, http.MethodGet, "/api/v1/auth/me", nil, token)
	assert.Equal(t, http.StatusUnauthorized, resp2.StatusCode)
}

func TestRegisterFCMToken(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/auth/fcm-token", model.FCMTokenRequest{
		FCMToken: "fcm_test_token_" + uniqueUsername(),
	}, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
