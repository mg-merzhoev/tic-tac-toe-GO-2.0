//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type step struct {
	by  *user
	row int
	col int
}

// TestPvP_Lobby проверяет создание игры, список доступных игр и присоединение второго игрока.
func TestPvP_Lobby(t *testing.T) {
	t.Parallel()

	a, b, c := newUser(t), newUser(t), newUser(t)

	g := createGame(t, a, "user")
	require.Equal(t, "waiting_for_players", g.Status)
	require.Empty(t, g.PlayerID)
	require.Len(t, g.Players, 2)
	require.Equal(t, a.ID, g.Players[0].ID)
	require.Equal(t, "X", g.Players[0].Mark)
	require.Empty(t, g.Players[1].ID)
	require.Equal(t, "O", g.Players[1].Mark)

	require.Contains(t, gameIDs(listAvailable(t, b)), g.ID)
	require.NotContains(t, gameIDs(listAvailable(t, a)), g.ID)

	requireError(t, sendMove(t, a, g, g.Field.with(0, 0, markCross)), http.StatusConflict)
	requireError(t, join(t, a, g.ID), http.StatusConflict)

	r := join(t, b, g.ID)
	require.Equal(t, http.StatusOK, r.Status, "body: %s", r.Body)
	joined := decode[gameResp](t, r)
	require.Equal(t, "player_turn", joined.Status)
	require.Equal(t, a.ID, joined.PlayerID)
	require.Equal(t, b.ID, joined.Players[1].ID)

	require.NotContains(t, gameIDs(listAvailable(t, c)), g.ID)
	requireError(t, join(t, c, g.ID), http.StatusConflict)
	requireError(t, sendMove(t, c, joined, joined.Field.with(0, 0, markCross)), http.StatusForbidden)

	require.Equal(t, joined, getGame(t, c, g.ID))
}

// TestPvP_TurnOrder проверяет очерёдность ходов и сохранение состояния между запросами.
func TestPvP_TurnOrder(t *testing.T) {
	t.Parallel()

	a, b, g := startPvP(t)

	requireError(t, sendMove(t, b, g, g.Field.with(0, 0, markNought)), http.StatusConflict)

	g = move(t, a, g, 1, 1)
	require.Equal(t, "player_turn", g.Status)
	require.Equal(t, b.ID, g.PlayerID)
	require.Equal(t, markCross, g.Field[1][1])

	requireError(t, sendMove(t, a, g, g.Field.with(0, 0, markCross)), http.StatusConflict)

	g = move(t, b, g, 0, 0)
	require.Equal(t, a.ID, g.PlayerID)
	require.Equal(t, markNought, g.Field[0][0])

	require.Equal(t, g, getGame(t, a, g.ID))
}

// TestPvP_Win доигрывает партию до победы создателя игры и проверяет отказ на ходы после неё.
func TestPvP_Win(t *testing.T) {
	t.Parallel()

	a, b, g := startPvP(t)

	steps := []step{{a, 0, 0}, {b, 1, 0}, {a, 0, 1}, {b, 1, 1}, {a, 0, 2}}
	for _, s := range steps {
		g = move(t, s.by, g, s.row, s.col)
	}

	require.Equal(t, "player_won", g.Status)
	require.Equal(t, a.ID, g.PlayerID)

	for _, u := range []*user{a, b} {
		r := sendMove(t, u, g, g.Field)
		require.Equal(t, http.StatusConflict, r.Status, "body: %s", r.Body)
		require.Equal(t, "player_won", decode[gameResp](t, r).Status)
	}

	require.Equal(t, g, getGame(t, b, g.ID))
}

// TestPvP_Draw доигрывает партию до ничьей.
func TestPvP_Draw(t *testing.T) {
	t.Parallel()

	a, b, g := startPvP(t)

	steps := []step{
		{a, 0, 0}, {b, 0, 1}, {a, 0, 2},
		{b, 1, 2}, {a, 1, 0}, {b, 2, 0},
		{a, 1, 1}, {b, 2, 2}, {a, 2, 1},
	}
	for i, s := range steps {
		g = move(t, s.by, g, s.row, s.col)
		if i < len(steps)-1 {
			require.Equal(t, "player_turn", g.Status, "step %d", i)
		}
	}

	require.Equal(t, "draw", g.Status)
	require.Empty(t, g.PlayerID)
	require.Empty(t, g.Field.cells(0))

	requireError(t, sendMove(t, a, g, g.Field), http.StatusConflict)
	require.Equal(t, g, getGame(t, b, g.ID))
}
