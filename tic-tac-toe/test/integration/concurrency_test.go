//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestConcurrency_JoinSameGame проверяет, что при одновременных запросах к игре присоединяется ровно один пользователь.
func TestConcurrency_JoinSameGame(t *testing.T) {
	t.Parallel()

	owner := newUser(t)
	g := createGame(t, owner, "user")

	const joiners = 8
	users := make([]*user, joiners)
	for i := range users {
		users[i] = newUser(t)
	}

	statuses := make([]int, joiners)
	errs := make([]error, joiners)

	var wg sync.WaitGroup
	for i := range users {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r, err := client.send(http.MethodPost, "/game/"+g.ID+"/join", users[i].auth(), nil)
			statuses[i], errs[i] = r.Status, err
		}(i)
	}
	wg.Wait()

	winner := -1
	conflicts := 0
	for i := range users {
		require.NoError(t, errs[i])
		switch statuses[i] {
		case http.StatusOK:
			require.Equal(t, -1, winner, "more than one user joined the game")
			winner = i
		case http.StatusConflict:
			conflicts++
		default:
			require.FailNow(t, "unexpected status", "user %d: %d", i, statuses[i])
		}
	}

	require.NotEqual(t, -1, winner)
	require.Equal(t, joiners-1, conflicts)
	require.Equal(t, users[winner].ID, getGame(t, owner, g.ID).Players[1].ID)
}

// TestConcurrency_ParallelGames проверяет, что несколько игр с компьютером идут одновременно независимо друг от друга.
func TestConcurrency_ParallelGames(t *testing.T) {
	t.Parallel()

	for i := 0; i < 10; i++ {
		t.Run(fmt.Sprintf("game_%d", i), func(t *testing.T) {
			t.Parallel()

			u := newUser(t)
			g := createGame(t, u, "computer")
			g = move(t, u, g, 0, 0)

			require.Equal(t, "player_turn", g.Status)
			require.Len(t, g.Field.cells(markCross), 1)
			require.Len(t, g.Field.cells(markNought), 1)
		})
	}
}
