//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// TestGameVsComputer_PlayToTheEnd играет с компьютером до конца и проверяет отказ на ход в завершённой игре.
func TestGameVsComputer_PlayToTheEnd(t *testing.T) {
	t.Parallel()

	u := newUser(t)

	g := createGame(t, u, "computer")
	require.Equal(t, "player_turn", g.Status)
	require.Equal(t, u.ID, g.PlayerID)
	require.Len(t, g.Players, 2)
	require.Equal(t, u.ID, g.Players[0].ID)
	require.Equal(t, "X", g.Players[0].Mark)
	require.Equal(t, computerID, g.Players[1].ID)
	require.Equal(t, "O", g.Players[1].Mark)

	for i := 0; i < 5 && g.Status == "player_turn"; i++ {
		empty := g.Field.cells(0)
		require.NotEmpty(t, empty)

		before := len(g.Field.cells(markNought))
		g = move(t, u, g, empty[0][0], empty[0][1])
		if g.Status == "player_turn" {
			require.Equal(t, before+1, len(g.Field.cells(markNought)), "computer must answer every move")
		}
	}

	require.Contains(t, []string{"draw", "player_won"}, g.Status)
	if g.Status == "player_won" {
		require.Equal(t, computerID, g.PlayerID, "minimax computer must not lose")
	}

	r := sendMove(t, u, g, g.Field)
	require.Equal(t, http.StatusConflict, r.Status, "body: %s", r.Body)
	require.NotEmpty(t, decode[errorResp](t, r).Error)

	finished := decode[gameResp](t, r)
	require.Equal(t, g.Status, finished.Status)
	require.Equal(t, g.Field, finished.Field)

	require.Equal(t, g, getGame(t, u, g.ID))
}

// TestGameVsComputer_InvalidMoves проверяет отказ на некорректные поля и то, что отказ не меняет игру.
func TestGameVsComputer_InvalidMoves(t *testing.T) {
	t.Parallel()

	u := newUser(t)
	g := createGame(t, u, "computer")
	g = move(t, u, g, 0, 0)

	empty := g.Field.cells(0)
	require.GreaterOrEqual(t, len(empty), 2)
	e0, e1 := empty[0], empty[1]

	computerCells := g.Field.cells(markNought)
	require.Len(t, computerCells, 1)
	cc := computerCells[0]

	cases := []struct {
		name  string
		field board
	}{
		{"no new move", g.Field},
		{"two new moves", g.Field.with(e0[0], e0[1], markCross).with(e1[0], e1[1], markCross)},
		{"opponent mark", g.Field.with(e0[0], e0[1], markNought)},
		{"invalid cell value", g.Field.with(e0[0], e0[1], 7)},
		{"erased own move", g.Field.with(0, 0, 0).with(e0[0], e0[1], markCross)},
		{"overwritten computer move", g.Field.with(cc[0], cc[1], markCross)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireError(t, sendMove(t, u, g, tc.field), http.StatusBadRequest)
		})
	}

	require.Equal(t, g, getGame(t, u, g.ID))

	stranger := newUser(t)
	r := sendMove(t, stranger, g, g.Field.with(e0[0], e0[1], markCross))
	requireError(t, r, http.StatusForbidden)
}

// TestGame_CreateValidation проверяет отказ на некорректный запрос создания игры.
func TestGame_CreateValidation(t *testing.T) {
	t.Parallel()

	u := newUser(t)

	cases := []struct {
		name string
		body any
	}{
		{"unknown opponent", map[string]string{"opponent": "robot"}},
		{"empty opponent", map[string]string{"opponent": ""}},
		{"broken json", []byte("{not json")},
		{"empty body", []byte("")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := client.do(t, http.MethodPost, "/game", u.auth(), tc.body)
			requireError(t, r, http.StatusBadRequest)
		})
	}
}

// TestGame_NotFoundAndBadID проверяет ответы на несуществующие и некорректные идентификаторы игры.
func TestGame_NotFoundAndBadID(t *testing.T) {
	t.Parallel()

	u := newUser(t)
	missing := uuid.NewString()
	var empty board

	requireError(t, client.do(t, http.MethodGet, "/game/"+missing, u.auth(), nil), http.StatusNotFound)
	requireError(t, client.do(t, http.MethodGet, "/game/not-a-uuid", u.auth(), nil), http.StatusBadRequest)

	r := client.do(t, http.MethodPost, "/game/"+missing, u.auth(), map[string]any{"field": empty.with(0, 0, markCross)})
	requireError(t, r, http.StatusNotFound)

	r = client.do(t, http.MethodPost, "/game/not-a-uuid", u.auth(), map[string]any{"field": empty})
	requireError(t, r, http.StatusBadRequest)

	requireError(t, join(t, u, missing), http.StatusNotFound)
	requireError(t, join(t, u, "not-a-uuid"), http.StatusBadRequest)
}
