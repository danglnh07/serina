package web

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"serina/src/core/engine"
)

func newTestServer() *Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := NewServer(logger)
	server.engineTime = 25 * time.Millisecond
	return server
}

func TestApplyDevelopment(t *testing.T) {
	tests := []struct {
		name      string
		value     uint64
		operation string
		direction int
		amount    int
		index     int
		want      uint64
		wantErr   bool
	}{
		{name: "set", value: 42, operation: "set", want: 42},
		{name: "toggle on", value: 0, operation: "toggle", index: 0, want: 1},
		{name: "toggle off", value: 1, operation: "toggle", index: 0, want: 0},
		{name: "toggle last bit", value: 0, operation: "toggle", index: 63, want: 1 << 63},
		{name: "rank left", value: 1, operation: "shift", direction: engine.Rank, amount: 1, want: 1 << engine.Rank},
		{name: "rank right", value: 1 << engine.Rank, operation: "shift", direction: engine.Rank, amount: -1, want: 1},
		{name: "file left", value: 1, operation: "shift", direction: engine.File, amount: 1, want: 1 << engine.File},
		{name: "file right", value: 1 << engine.File, operation: "shift", direction: engine.File, amount: -1, want: 1},
		{name: "diagonal left", value: 1, operation: "shift", direction: engine.Diagonal, amount: 1, want: 1 << engine.Diagonal},
		{name: "diagonal right", value: 1 << engine.Diagonal, operation: "shift", direction: engine.Diagonal, amount: -1, want: 1},
		{name: "anti diagonal left", value: 1, operation: "shift", direction: engine.AntiDiagonal, amount: 1, want: 1 << engine.AntiDiagonal},
		{name: "anti diagonal right", value: 1 << engine.AntiDiagonal, operation: "shift", direction: engine.AntiDiagonal, amount: -1, want: 1},
		{name: "flip horizontal", value: 1, operation: "flip", want: 1 << 56},
		{name: "invalid direction", operation: "shift", direction: 3, wantErr: true},
		{name: "invalid index low", operation: "toggle", index: -1, wantErr: true},
		{name: "invalid index high", operation: "toggle", index: 64, wantErr: true},
		{name: "unknown operation", operation: "rotate", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := applyDevelopment(tt.value, tt.operation, tt.direction, tt.amount, tt.index)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got value %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseUint64(t *testing.T) {
	tests := []struct {
		raw  string
		want uint64
	}{
		{raw: "0", want: 0},
		{raw: "18446744073709551615", want: ^uint64(0)},
		{raw: "0x10", want: 16},
		{raw: "0b1010", want: 10},
		{raw: "1_000", want: 1000},
	}

	for _, tt := range tests {
		got, err := parseUint64(tt.raw)
		if err != nil {
			t.Fatalf("parseUint64(%q) error: %v", tt.raw, err)
		}
		if got != tt.want {
			t.Fatalf("parseUint64(%q) = %d, want %d", tt.raw, got, tt.want)
		}
	}

	for _, raw := range []string{"", "-1", "18446744073709551616", "abc"} {
		if _, err := parseUint64(raw); err == nil {
			t.Fatalf("parseUint64(%q) expected an error", raw)
		}
	}
}

func TestDevelopmentAPI(t *testing.T) {
	server := newTestServer()
	body := `{"value":"1","operation":"flip"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/development", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var response struct {
		Data devAPIResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Data.Value != "72057594037927936" {
		t.Fatalf("value = %s", response.Data.Value)
	}
	if len(response.Data.SetBits) != 1 || response.Data.SetBits[0] != 56 {
		t.Fatalf("setBits = %v", response.Data.SetBits)
	}
	if len(response.Data.Squares) != 1 || response.Data.Squares[0] != "h8" {
		t.Fatalf("squares = %v", response.Data.Squares)
	}
}

func TestPerftAPI(t *testing.T) {
	server := newTestServer()
	body := `{"fen":"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1","depth":2}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/perft", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var response struct {
		Data perftAPIResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Data.Total != 400 {
		t.Fatalf("total = %d, want 400", response.Data.Total)
	}
	if len(response.Data.Divide) != 20 {
		t.Fatalf("divide len = %d, want 20", len(response.Data.Divide))
	}
}

func TestPerftAPIRejectsInvalidInput(t *testing.T) {
	server := newTestServer()
	for _, body := range []string{
		`{"fen":"not a fen","depth":2}`,
		`{"fen":"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1","depth":0}`,
		`{"fen":"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1","depth":99}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/perft", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %s: status = %d, want 400", body, rec.Code)
		}
	}
}

func TestPlayAPI(t *testing.T) {
	server := newTestServer()

	// Start as White.
	rec := postJSON(t, server, "/api/v1/play/new", `{"color":"white"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("new game status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state := decodePlayState(t, rec)
	if state.Color != "white" || len(state.Moves) != 0 || !state.PlayerTurn || len(state.Legal) == 0 {
		t.Fatalf("unexpected initial state: %+v", state)
	}

	// Play a move and let the engine answer.
	rec = postJSON(t, server, "/api/v1/play/move", `{"color":"white","moves":[],"move":"e2e4"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("move status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if len(state.Moves) != 2 || state.Moves[0] != "e2e4" || state.Moves[1] == "" {
		t.Fatalf("unexpected moves after engine reply: %v", state.Moves)
	}
	if !state.PlayerTurn || state.GameOver {
		t.Fatalf("expected player's turn after engine reply: %+v", state)
	}
	if len(state.History) != 1 || state.History[0].White != "e2e4" || state.History[0].Black == "" {
		t.Fatalf("unexpected history: %+v", state.History)
	}

	// Restore from the persisted move list.
	rec = postJSON(t, server, "/api/v1/play/state", `{"color":"white","moves":["e2e4","e7e6"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("state status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if len(state.Moves) != 2 || state.Moves[1] != "e7e6" || !state.PlayerTurn {
		t.Fatalf("unexpected restored state: %+v", state)
	}

	// Illegal moves and out-of-turn requests are rejected.
	rec = postJSON(t, server, "/api/v1/play/move", `{"color":"white","moves":[],"move":"e2e5"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("illegal move status = %d, want 400", rec.Code)
	}
	rec = postJSON(t, server, "/api/v1/play/move", `{"color":"white","moves":["e2e4"],"move":"e7e5"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("out-of-turn status = %d, want 400", rec.Code)
	}

	// Starting as Black makes the engine move first.
	rec = postJSON(t, server, "/api/v1/play/new", `{"color":"black"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("new black game status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if len(state.Moves) != 1 || state.Color != "black" || state.Turn != "black" || !state.PlayerTurn {
		t.Fatalf("unexpected black game state: %+v", state)
	}
}

func TestPlayConfigAPI(t *testing.T) {
	server := newTestServer()

	// Defaults preserve the existing API behavior.
	rec := postJSON(t, server, "/api/v1/play/new", `{"color":"white"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("default new game status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state := decodePlayState(t, rec)
	if state.EngineTimeMs != 25 || state.MaxDepth != playMaxDepth {
		t.Fatalf("default config = %d ms / depth %d", state.EngineTimeMs, state.MaxDepth)
	}

	// Explicit per-game settings are returned and carried by each step.
	rec = postJSON(t, server, "/api/v1/play/new", `{"color":"white","engineTimeMs":60,"maxDepth":2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("configured new game status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if state.EngineTimeMs != 60 || state.MaxDepth != 2 {
		t.Fatalf("configured state = %d ms / depth %d", state.EngineTimeMs, state.MaxDepth)
	}

	rec = postJSON(t, server, "/api/v1/play/player-move", `{"color":"white","moves":[],"move":"e2e4","engineTimeMs":60,"maxDepth":2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("configured player step status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if state.EngineTimeMs != 60 || state.MaxDepth != 2 {
		t.Fatalf("player step config = %d ms / depth %d", state.EngineTimeMs, state.MaxDepth)
	}

	rec = postJSON(t, server, "/api/v1/play/engine-move", `{"color":"white","moves":["e2e4"],"engineTimeMs":60,"maxDepth":2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("configured engine step status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if state.EngineTimeMs != 60 || state.MaxDepth != 2 || len(state.Moves) != 2 {
		t.Fatalf("engine step config = %d ms / depth %d, moves = %v", state.EngineTimeMs, state.MaxDepth, state.Moves)
	}

	rec = postJSON(t, server, "/api/v1/play/state", `{"color":"white","moves":["e2e4","e7e6"],"engineTimeMs":900,"maxDepth":3}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("configured restore status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if state.EngineTimeMs != 900 || state.MaxDepth != 3 {
		t.Fatalf("restored config = %d ms / depth %d", state.EngineTimeMs, state.MaxDepth)
	}

	rec = postJSON(t, server, "/api/v1/play/new", `{"color":"black","engineTimeMs":60,"maxDepth":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("configured black game status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if state.EngineTimeMs != 60 || state.MaxDepth != 1 || len(state.Moves) != 1 {
		t.Fatalf("configured black state = %d ms / depth %d, moves = %v", state.EngineTimeMs, state.MaxDepth, state.Moves)
	}
}

func TestPlayConfigValidation(t *testing.T) {
	server := newTestServer()
	for _, body := range []string{
		`{"color":"white","engineTimeMs":49}`,
		`{"color":"white","engineTimeMs":10001}`,
		`{"color":"white","maxDepth":0}`,
		`{"color":"white","maxDepth":31}`,
	} {
		rec := postJSON(t, server, "/api/v1/play/new", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %s: status = %d, want 400", body, rec.Code)
		}
	}

	rec := postForm(t, server, "/play/new", "color=white&engineTimeMs=49&maxDepth=2")
	if rec.Code != http.StatusOK {
		t.Fatalf("invalid setup status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "engine time must be between 50 and 10000 ms") {
		t.Fatalf("invalid setup body did not show the range error")
	}

	rec = postForm(t, server, "/play/player-move", "color=white&moves=&move=e2e4&maxDepth=99")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid move config status = %d, want 400", rec.Code)
	}
}

func TestPlayConfigHTML(t *testing.T) {
	server := newTestServer()

	req := httptest.NewRequest(http.MethodGet, "/play", nil)
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("play page status = %d", rec.Code)
	}
	page := rec.Body.String()
	for _, want := range []string{`name="engineTimeMs"`, `name="maxDepth"`, `value="700"`, `value="8"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("play setup missing %s", want)
		}
	}

	rec = postForm(t, server, "/play/new", "color=white&engineTimeMs=120&maxDepth=2")
	if rec.Code != http.StatusOK {
		t.Fatalf("configured new status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`data-engine-time-ms="120"`, `data-max-depth="2"`, `Engine 120 ms / depth 2`, `"engineTimeMs":120`} {
		if !strings.Contains(body, want) {
			t.Fatalf("configured new fragment missing %s", want)
		}
	}

	rec = postForm(t, server, "/play/player-move", "color=white&moves=&move=e2e4&engineTimeMs=120&maxDepth=2")
	if rec.Code != http.StatusOK {
		t.Fatalf("configured player move status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body = rec.Body.String()
	for _, want := range []string{`data-engine-time-ms="120"`, `data-max-depth="2"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("player move fragment missing %s", want)
		}
	}

	rec = postForm(t, server, "/play/engine-move", "color=white&moves=e2e4&engineTimeMs=120&maxDepth=2")
	if rec.Code != http.StatusOK {
		t.Fatalf("configured engine move status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body = rec.Body.String()
	for _, want := range []string{`data-engine-time-ms="120"`, `data-max-depth="2"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("engine move fragment missing %s", want)
		}
	}

	rec = postForm(t, server, "/play/state", "color=white&moves=e2e4,e7e6&engineTimeMs=250&maxDepth=4")
	if rec.Code != http.StatusOK {
		t.Fatalf("configured restore status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body = rec.Body.String()
	for _, want := range []string{`data-engine-time-ms="250"`, `data-max-depth="4"`, `Engine 250 ms / depth 4`} {
		if !strings.Contains(body, want) {
			t.Fatalf("restore fragment missing %s", want)
		}
	}
}

func TestPlaySplitStepAPI(t *testing.T) {
	server := newTestServer()

	rec := postJSON(t, server, "/api/v1/play/new", `{"color":"white"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("new game status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state := decodePlayState(t, rec)
	if len(state.Moves) != 0 || !state.PlayerTurn || state.Thinking {
		t.Fatalf("unexpected initial state: %+v", state)
	}

	// The player's move is applied without waiting for the engine.
	rec = postJSON(t, server, "/api/v1/play/player-move", `{"color":"white","moves":[],"move":"e2e4"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("player move status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if len(state.Moves) != 1 || state.Moves[0] != "e2e4" {
		t.Fatalf("unexpected moves after player step: %v", state.Moves)
	}
	if state.Turn != "black" || state.PlayerTurn || !state.Thinking || state.GameOver {
		t.Fatalf("expected engine turn after player step: %+v", state)
	}

	// The player cannot move twice in a row.
	rec = postJSON(t, server, "/api/v1/play/player-move", `{"color":"white","moves":["e2e4"],"move":"e7e5"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("second player move status = %d, want 400", rec.Code)
	}

	// The engine step appends the reply.
	rec = postJSON(t, server, "/api/v1/play/engine-move", `{"color":"white","moves":["e2e4"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("engine move status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if len(state.Moves) != 2 || state.Moves[0] != "e2e4" || state.Moves[1] == "" {
		t.Fatalf("unexpected moves after engine step: %v", state.Moves)
	}
	if state.Turn != "white" || !state.PlayerTurn || state.Thinking || state.GameOver {
		t.Fatalf("expected player's turn after engine step: %+v", state)
	}

	// Engine cannot move on the player's turn.
	rec = postJSON(t, server, "/api/v1/play/engine-move", `{"color":"white","moves":["e2e4","e7e6"]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("engine move on player turn status = %d, want 400", rec.Code)
	}

	// Restoring mid-engine-turn reports Thinking so the browser can resume.
	rec = postJSON(t, server, "/api/v1/play/state", `{"color":"white","moves":["e2e4"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("state status = %d, body = %s", rec.Code, rec.Body.String())
	}
	state = decodePlayState(t, rec)
	if len(state.Moves) != 1 || state.Turn != "black" || state.PlayerTurn || !state.Thinking {
		t.Fatalf("unexpected restored mid-engine state: %+v", state)
	}
}

func TestPlaySplitStepHTML(t *testing.T) {
	server := newTestServer()

	// Choosing Black returns the starting board first; the engine move is not
	// applied by /play/new.
	rec := postForm(t, server, "/play/new", "color=black")
	if rec.Code != http.StatusOK {
		t.Fatalf("new black status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`data-color="black"`, `data-moves=""`, `data-turn="white"`, `data-thinking="true"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("new black fragment missing %s", want)
		}
	}

	rec = postForm(t, server, "/play/new", "color=white")
	if rec.Code != http.StatusOK {
		t.Fatalf("new white status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body = rec.Body.String()
	for _, want := range []string{`data-color="white"`, `data-moves=""`, `data-turn="white"`, `data-thinking="false"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("new white fragment missing %s", want)
		}
	}

	rec = postForm(t, server, "/play/player-move", "color=white&moves=&move=e2e4")
	if rec.Code != http.StatusOK {
		t.Fatalf("player move status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body = rec.Body.String()
	for _, want := range []string{`data-moves="e2e4"`, `data-turn="black"`, `data-thinking="true"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("player move fragment missing %s", want)
		}
	}

	rec = postForm(t, server, "/play/engine-move", "color=white&moves=e2e4")
	if rec.Code != http.StatusOK {
		t.Fatalf("engine move status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body = rec.Body.String()
	for _, want := range []string{`data-moves="e2e4,`, `data-turn="white"`, `data-thinking="false"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("engine move fragment missing %s", want)
		}
	}

	// The combined HTML endpoint remains available.
	rec = postForm(t, server, "/play/move", "color=white&moves=&move=e2e4")
	if rec.Code != http.StatusOK {
		t.Fatalf("combined move status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `data-moves="e2e4,`) {
		t.Fatalf("combined move fragment did not include the engine reply")
	}
}

func TestPlayStatusCheckmateAndStalemate(t *testing.T) {
	server := newTestServer()

	// Fool's mate: White is checkmated, Black wins.
	pos := mustPlayPosition(t, server, "rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3")
	status, winner, text, gameOver := server.playStatus("white", pos)
	if status != "checkmate" || winner != "black" || !gameOver || !strings.Contains(text, "engine wins") {
		t.Fatalf("white mate: status=%q winner=%q text=%q gameOver=%v", status, winner, text, gameOver)
	}
	status, _, text, _ = server.playStatus("black", pos)
	if status != "checkmate" || !strings.Contains(text, "you win") {
		t.Fatalf("black mate: status=%q text=%q", status, text)
	}

	// Black to move with no legal moves and not in check.
	pos = mustPlayPosition(t, server, "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1")
	status, winner, _, gameOver = server.playStatus("white", pos)
	if status != "stalemate" || winner != "" || !gameOver {
		t.Fatalf("stalemate: status=%q winner=%q gameOver=%v", status, winner, gameOver)
	}
}

func TestWebPositionsShareServerKeys(t *testing.T) {
	server := newTestServer()

	first, err := server.newPosition(startFEN)
	if err != nil {
		t.Fatalf("newPosition error: %v", err)
	}
	second, err := server.newPosition("8/8/8/8/8/8/8/K6k b - - 0 1")
	if err != nil {
		t.Fatalf("newPosition error: %v", err)
	}

	if !slices.Equal(first.Keys, server.base.Keys) || !slices.Equal(second.Keys, server.base.Keys) {
		t.Fatal("web positions did not reuse the server's Zobrist keys")
	}
	if len(first.History) != 0 || len(second.History) != 0 {
		t.Fatal("new web positions should start with an empty history")
	}
}

func TestSpecialMoveRecognition(t *testing.T) {
	castling := mustFEN(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")
	for _, notation := range []string{"e1g1", "e1c1"} {
		move, ok := findPlayMove(castling, notation)
		if !ok {
			t.Fatalf("castling move %s not found", notation)
		}
		if moveUCI(move) != notation {
			t.Fatalf("moveUCI = %q, want %q", moveUCI(move), notation)
		}
	}

	promotion := mustFEN(t, "8/P7/8/8/8/8/7p/4K2k w - - 0 1")
	for _, notation := range []string{"a7a8q", "a7a8r", "a7a8b", "a7a8n"} {
		move, ok := findPlayMove(promotion, notation)
		if !ok {
			t.Fatalf("promotion move %s not found", notation)
		}
		if moveUCI(move) != notation {
			t.Fatalf("moveUCI = %q, want %q", moveUCI(move), notation)
		}
	}
}

func TestPagesRender(t *testing.T) {
	server := newTestServer()
	for _, path := range []string{"/perft", "/play", "/development"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		server.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "chessboard") {
			t.Fatalf("%s did not render a board", path)
		}
	}
}

func postJSON(t *testing.T, server *Server, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	return rec
}

func postForm(t *testing.T, server *Server, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	return rec
}

func decodePlayState(t *testing.T, rec *httptest.ResponseRecorder) playState {
	t.Helper()
	var response struct {
		Data playState `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode play response: %v; body = %s", err, rec.Body.String())
	}
	return response.Data
}

func mustFEN(t *testing.T, fen string) *engine.Chess {
	t.Helper()
	chess := engine.NewChess()
	if err := chess.FEN(fen); err != nil {
		t.Fatalf("invalid test FEN %q: %v", fen, err)
	}
	return chess
}

func mustPlayPosition(t *testing.T, server *Server, fen string) *playPosition {
	t.Helper()
	position, err := server.newPosition(fen)
	if err != nil {
		t.Fatalf("invalid test FEN %q: %v", fen, err)
	}
	return &playPosition{Serina: position}
}
