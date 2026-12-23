//go:build integration

package integration

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const (
	testPassword = "password123"
	computerID   = "00000000-0000-0000-0000-000000000000"
	markCross    = 1
	markNought   = 2
)

var client *apiClient

// apiClient — HTTP-клиент к тестовому серверу приложения.
type apiClient struct {
	baseURL string
	http    *http.Client
}

type response struct {
	Status int
	Header http.Header
	Body   []byte
}

type user struct {
	ID       string
	Login    string
	Password string
}

type board [3][3]int

type playerResp struct {
	ID   string `json:"id"`
	Mark string `json:"mark"`
}

type gameResp struct {
	ID       string       `json:"id"`
	Status   string       `json:"status"`
	PlayerID string       `json:"player_id"`
	Field    board        `json:"field"`
	Players  []playerResp `json:"players"`
}

type errorResp struct {
	Error string `json:"error"`
}

type successResp struct {
	Success bool `json:"success"`
}

type idResp struct {
	ID string `json:"id"`
}

type userResp struct {
	ID    string `json:"id"`
	Login string `json:"login"`
}

// with возвращает копию поля с изменённой клеткой.
func (b board) with(row, col, val int) board {
	b[row][col] = val
	return b
}

// cells возвращает координаты всех клеток с указанным значением.
func (b board) cells(val int) [][2]int {
	var cells [][2]int
	for r := range b {
		for c := range b[r] {
			if b[r][c] == val {
				cells = append(cells, [2]int{r, c})
			}
		}
	}
	return cells
}

// send выполняет запрос; body может быть nil, []byte (отправляется как есть) или значением для JSON.
func (c *apiClient) send(method, path, auth string, body any) (response, error) {
	var reader io.Reader
	switch b := body.(type) {
	case nil:
	case []byte:
		reader = bytes.NewReader(b)
	default:
		data, err := json.Marshal(b)
		if err != nil {
			return response{}, err
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return response{}, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return response{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return response{}, err
	}
	return response{Status: resp.StatusCode, Header: resp.Header, Body: data}, nil
}

// do выполняет запрос и останавливает тест при сетевой ошибке.
func (c *apiClient) do(t *testing.T, method, path, auth string, body any) response {
	t.Helper()

	resp, err := c.send(method, path, auth, body)
	require.NoError(t, err)
	return resp
}

// decode разбирает тело ответа в значение типа T.
func decode[T any](t *testing.T, r response) T {
	t.Helper()

	var v T
	require.NoError(t, json.Unmarshal(r.Body, &v), "body: %s", r.Body)
	return v
}

// requireError проверяет статус ответа и наличие описания ошибки в теле.
func requireError(t *testing.T, r response, status int) {
	t.Helper()

	require.Equal(t, status, r.Status, "body: %s", r.Body)
	require.NotEmpty(t, decode[errorResp](t, r).Error)
}

// basicAuth формирует значение заголовка Authorization.
func basicAuth(login, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(login+":"+password))
}

// auth возвращает заголовок авторизации пользователя; для nil — пустую строку.
func (u *user) auth() string {
	if u == nil {
		return ""
	}
	return basicAuth(u.Login, u.Password)
}

// uniqueLogin возвращает логин, не пересекающийся с логинами других тестов.
func uniqueLogin(prefix string) string {
	return prefix + uuid.NewString()[:8]
}

// newUser регистрирует нового пользователя, входит под ним и возвращает его с UUID.
func newUser(t *testing.T) *user {
	t.Helper()

	u := &user{Login: uniqueLogin("u_"), Password: testPassword}

	signUp := client.do(t, http.MethodPost, "/auth/signup", "",
		map[string]string{"login": u.Login, "password": u.Password})
	require.Equal(t, http.StatusCreated, signUp.Status, "body: %s", signUp.Body)

	signIn := client.do(t, http.MethodPost, "/auth/login", u.auth(), nil)
	require.Equal(t, http.StatusOK, signIn.Status, "body: %s", signIn.Body)

	u.ID = decode[idResp](t, signIn).ID
	require.NotEmpty(t, u.ID)
	return u
}

// createGame создаёт игру с соперником "user" или "computer".
func createGame(t *testing.T, u *user, opponent string) gameResp {
	t.Helper()

	r := client.do(t, http.MethodPost, "/game", u.auth(), map[string]string{"opponent": opponent})
	require.Equal(t, http.StatusCreated, r.Status, "body: %s", r.Body)
	return decode[gameResp](t, r)
}

// getGame возвращает сохранённое состояние игры.
func getGame(t *testing.T, u *user, id string) gameResp {
	t.Helper()

	r := client.do(t, http.MethodGet, "/game/"+id, u.auth(), nil)
	require.Equal(t, http.StatusOK, r.Status, "body: %s", r.Body)
	return decode[gameResp](t, r)
}

// listAvailable возвращает игры, ожидающие второго игрока.
func listAvailable(t *testing.T, u *user) []gameResp {
	t.Helper()

	r := client.do(t, http.MethodGet, "/game/available", u.auth(), nil)
	require.Equal(t, http.StatusOK, r.Status, "body: %s", r.Body)
	return decode[[]gameResp](t, r)
}

// gameIDs собирает идентификаторы игр из списка.
func gameIDs(games []gameResp) []string {
	ids := make([]string, 0, len(games))
	for _, g := range games {
		ids = append(ids, g.ID)
	}
	return ids
}

// join отправляет запрос на присоединение к игре и возвращает сырой ответ.
func join(t *testing.T, u *user, id string) response {
	t.Helper()

	return client.do(t, http.MethodPost, "/game/"+id+"/join", u.auth(), nil)
}

// sendMove отправляет произвольное поле как ход и возвращает сырой ответ.
func sendMove(t *testing.T, u *user, g gameResp, field board) response {
	t.Helper()

	return client.do(t, http.MethodPost, "/game/"+g.ID, u.auth(), map[string]any{"field": field})
}

// markOf возвращает значок пользователя в игре в виде значения клетки.
func markOf(t *testing.T, g gameResp, u *user) int {
	t.Helper()

	for _, p := range g.Players {
		if p.ID != u.ID {
			continue
		}
		if p.Mark == "X" {
			return markCross
		}
		return markNought
	}
	require.FailNow(t, "user is not a player of the game", "user %s, game %s", u.ID, g.ID)
	return 0
}

// move ставит значок пользователя в клетку, ожидает успешный ответ и возвращает игру.
func move(t *testing.T, u *user, g gameResp, row, col int) gameResp {
	t.Helper()

	r := sendMove(t, u, g, g.Field.with(row, col, markOf(t, g, u)))
	require.Equal(t, http.StatusOK, r.Status, "body: %s", r.Body)
	return decode[gameResp](t, r)
}

// startPvP создаёт двух пользователей и начатую игру между ними; первым ходит a.
func startPvP(t *testing.T) (*user, *user, gameResp) {
	t.Helper()

	a, b := newUser(t), newUser(t)
	g := createGame(t, a, "user")

	r := join(t, b, g.ID)
	require.Equal(t, http.StatusOK, r.Status, "body: %s", r.Body)
	return a, b, decode[gameResp](t, r)
}
