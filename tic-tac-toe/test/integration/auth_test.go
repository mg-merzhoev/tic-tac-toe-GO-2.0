//go:build integration

package integration

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// TestAuth_SignUpAndLogin проверяет регистрацию, вход и отказ при повторной регистрации того же логина.
func TestAuth_SignUpAndLogin(t *testing.T) {
	t.Parallel()

	login := uniqueLogin("auth_")
	creds := map[string]string{"login": login, "password": testPassword}

	signUp := client.do(t, http.MethodPost, "/auth/signup", "", creds)
	require.Equal(t, http.StatusCreated, signUp.Status, "body: %s", signUp.Body)
	require.True(t, decode[successResp](t, signUp).Success)

	signIn := client.do(t, http.MethodPost, "/auth/login", basicAuth(login, testPassword), nil)
	require.Equal(t, http.StatusOK, signIn.Status, "body: %s", signIn.Body)
	require.NoError(t, uuid.Validate(decode[idResp](t, signIn).ID))

	duplicate := client.do(t, http.MethodPost, "/auth/signup", "", creds)
	requireError(t, duplicate, http.StatusConflict)
}

// TestAuth_SignUpValidation проверяет отказ на некорректные логин, пароль и тело запроса.
func TestAuth_SignUpValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		login    string
		password string
	}{
		{"login too short", "ab", testPassword},
		{"login too long", strings.Repeat("a", 33), testPassword},
		{"login with colon", "bad:login", testPassword},
		{"login with space", "bad login", testPassword},
		{"non-latin login", "логин_пользователя", testPassword},
		{"password too short", uniqueLogin("val_"), "short"},
		{"password too long", uniqueLogin("val_"), strings.Repeat("a", 73)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := client.do(t, http.MethodPost, "/auth/signup", "",
				map[string]string{"login": tc.login, "password": tc.password})
			requireError(t, r, http.StatusBadRequest)
		})
	}

	t.Run("broken json", func(t *testing.T) {
		r := client.do(t, http.MethodPost, "/auth/signup", "", []byte("{not json"))
		requireError(t, r, http.StatusBadRequest)
	})
}

// TestAuth_LoginFailures проверяет, что неверные данные авторизации дают 401.
func TestAuth_LoginFailures(t *testing.T) {
	t.Parallel()

	u := newUser(t)

	cases := []struct {
		name   string
		header string
	}{
		{"wrong password", basicAuth(u.Login, "wrong-password")},
		{"unknown login", basicAuth(uniqueLogin("ghost_"), testPassword)},
		{"missing header", ""},
		{"not base64", "Basic !!!"},
		{"no colon", "Basic " + base64.StdEncoding.EncodeToString([]byte("nocolon"))},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := client.do(t, http.MethodPost, "/auth/login", tc.header, nil)
			requireError(t, r, http.StatusUnauthorized)
			require.NotEmpty(t, r.Header.Get("WWW-Authenticate"))
		})
	}

	t.Run("raw base64 without prefix", func(t *testing.T) {
		header := strings.TrimPrefix(basicAuth(u.Login, u.Password), "Basic ")
		r := client.do(t, http.MethodPost, "/auth/login", header, nil)
		require.Equal(t, http.StatusOK, r.Status, "body: %s", r.Body)
		require.Equal(t, u.ID, decode[idResp](t, r).ID)
	})
}

// TestAuth_ProtectedEndpoints проверяет, что все эндпоинты, кроме регистрации и входа, требуют авторизации.
func TestAuth_ProtectedEndpoints(t *testing.T) {
	t.Parallel()

	u := newUser(t)
	id := uuid.NewString()

	endpoints := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/game"},
		{http.MethodGet, "/game/available"},
		{http.MethodGet, "/game/" + id},
		{http.MethodPost, "/game/" + id},
		{http.MethodPost, "/game/" + id + "/join"},
		{http.MethodGet, "/user/" + id},
	}

	for _, ep := range endpoints {
		t.Run(ep.method+" "+ep.path, func(t *testing.T) {
			anonymous := client.do(t, ep.method, ep.path, "", nil)
			requireError(t, anonymous, http.StatusUnauthorized)

			wrongPassword := client.do(t, ep.method, ep.path, basicAuth(u.Login, "wrong-password"), nil)
			requireError(t, wrongPassword, http.StatusUnauthorized)
		})
	}
}
