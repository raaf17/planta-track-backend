package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/stretchr/testify/require"
)

func doRequest(t *testing.T, method, path string, body interface{}, token string) *http.Response {
	t.Helper()
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		bodyReader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, 30000)
	require.NoError(t, err)
	return resp
}

func parseBody[T any](t *testing.T, resp *http.Response) model.WebResponse[T] {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var result model.WebResponse[T]
	require.NoError(t, json.Unmarshal(b, &result))
	return result
}

func parsePagedBody[T any](t *testing.T, resp *http.Response) model.WebResponsePaged[T] {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var result model.WebResponsePaged[T]
	require.NoError(t, json.Unmarshal(b, &result))
	return result
}

func loginAs(t *testing.T, username, password string) string {
	t.Helper()
	resp := doRequest(t, http.MethodPost, "/api/v1/auth/login", model.LoginRequest{
		Username: username,
		Password: password,
	}, "")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	body := parseBody[model.LoginResponse](t, resp)
	require.NotEmpty(t, body.Data.AccessToken)
	return body.Data.AccessToken
}

func uniqueUsername() string {
	return "user_" + uuid.NewString()[:8]
}

func todayStr() string {
	return time.Now().Format("2006-01-02")
}

func fmtDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func mustMarshal(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func printResp(t *testing.T, resp *http.Response) {
	b, _ := io.ReadAll(resp.Body)
	fmt.Printf("[%s] %d: %s\n", t.Name(), resp.StatusCode, string(b))
}

func seedAdminToken(t *testing.T) string {
	t.Helper()
	return loginAs(t, "admin", "admin123")
}

func seedPekerjaToken(t *testing.T) string {
	t.Helper()
	return loginAs(t, "pekerja1", "pekerja123")
}
