//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// TestUser_Get проверяет получение информации о пользователе по UUID.
func TestUser_Get(t *testing.T) {
	t.Parallel()

	u, viewer := newUser(t), newUser(t)

	r := client.do(t, http.MethodGet, "/user/"+u.ID, viewer.auth(), nil)
	require.Equal(t, http.StatusOK, r.Status, "body: %s", r.Body)
	require.Equal(t, userResp{ID: u.ID, Login: u.Login}, decode[userResp](t, r))
	require.NotContains(t, string(r.Body), "password")

	r = client.do(t, http.MethodGet, "/user/"+computerID, viewer.auth(), nil)
	require.Equal(t, http.StatusOK, r.Status, "body: %s", r.Body)
	require.Equal(t, userResp{ID: computerID, Login: "computer"}, decode[userResp](t, r))

	requireError(t, client.do(t, http.MethodGet, "/user/"+uuid.NewString(), viewer.auth(), nil), http.StatusNotFound)
	requireError(t, client.do(t, http.MethodGet, "/user/not-a-uuid", viewer.auth(), nil), http.StatusBadRequest)
}
