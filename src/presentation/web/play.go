package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	serina "serina/src/core/application"
	"serina/src/core/engine"
)

const (
	playEngineTime = 700 * time.Millisecond
	playMaxDepth   = 8

	minPlayEngineTimeMs = 50
	maxPlayEngineTimeMs = 10_000
	minPlayMaxDepth     = 1
	maxPlayMaxDepth     = engine.MaximumDepthSupported
)

// MovePair is one row of the move history table.
type MovePair struct {
	Number int    `json:"number"`
	White  string `json:"white"`
	Black  string `json:"black"`
}

type playState struct {
	Color        string        `json:"color"`
	EngineTimeMs int           `json:"engineTimeMs"`
	MaxDepth     int           `json:"maxDepth"`
	ColorPrefix  string        `json:"-"`
	Moves        []string      `json:"moves"`
	MovesAttr    string        `json:"-"`
	Legal        map[int][]int `json:"legal"`
	LegalJSON    template.JS   `json:"-"`
	Board        BoardView     `json:"-"`
	Turn         string        `json:"turn"`
	PlayerTurn   bool          `json:"playerTurn"`
	Thinking     bool          `json:"thinking"`
	Status       string        `json:"status"`
	Winner       string        `json:"winner,omitempty"`
	StatusText   string        `json:"statusText"`
	GameOver     bool          `json:"gameOver"`
	LastFrom     int           `json:"lastFrom"`
	LastTo       int           `json:"lastTo"`
	History      []MovePair    `json:"history"`
	Error        string        `json:"error,omitempty"`
}

type playPosition struct {
	*serina.Serina
	moves       []engine.Move
	moveStrings []string
}

type playConfig struct {
	EngineTimeMs int `json:"engineTimeMs"`
	MaxDepth     int `json:"maxDepth"`
}

type playSetupView struct {
	Board           BoardView
	Error           string
	EngineTimeMs    int
	MaxDepth        int
	MinEngineTimeMs int
	MaxEngineTimeMs int
	MinDepth        int
	MaxDepthLimit   int
}

type playNewRequest struct {
	Color        string `json:"color"`
	EngineTimeMs *int   `json:"engineTimeMs"`
	MaxDepth     *int   `json:"maxDepth"`
}

type playStateRequest struct {
	Color        string   `json:"color"`
	Moves        []string `json:"moves"`
	EngineTimeMs *int     `json:"engineTimeMs"`
	MaxDepth     *int     `json:"maxDepth"`
}

type playMoveRequest struct {
	Color        string   `json:"color"`
	Moves        []string `json:"moves"`
	Move         string   `json:"move"`
	EngineTimeMs *int     `json:"engineTimeMs"`
	MaxDepth     *int     `json:"maxDepth"`
}

// PlayPage renders the play mode page.
func (server *Server) PlayPage(w http.ResponseWriter, r *http.Request) {
	position, err := server.newPosition(startFEN)
	if err != nil {
		server.logger.Error("failed to initialize play position", "error", err)
		http.Error(w, "failed to initialize position", http.StatusInternalServerError)
		return
	}
	board := buildBoard(position.Chess, false, 0, -1, -1)
	view := playSetupDefaults()
	view.Board = board
	server.renderPage(w, "play_page", "Play · Serina", "play", view)
}

// PlayNewHTML starts a new game and returns the play area fragment. The board
// is returned immediately; when the player chooses Black, the browser requests
// the engine's first move separately through /play/engine-move.
func (server *Server) PlayNewHTML(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	color, err := normalizeColor(r.FormValue("color"))
	if err != nil {
		server.render(w, "play_setup", server.playSetupError(err.Error()))
		return
	}
	cfg, err := server.parsePlayConfigForm(r)
	if err != nil {
		server.render(w, "play_setup", server.playSetupError(err.Error()))
		return
	}

	state, err := server.newGame(color, cfg)
	if err != nil {
		server.render(w, "play_setup", server.playSetupError(err.Error()))
		return
	}
	server.render(w, "play_area", state)
}

// PlayMoveHTML applies a player move, lets the engine reply and returns the
// updated play area fragment. It is kept as a single-request convenience; the
// browser UI uses the split player/engine endpoints instead.
func (server *Server) PlayMoveHTML(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	color, err := normalizeColor(r.FormValue("color"))
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.parsePlayConfigForm(r)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.applyPlayerMove(color, parseMovesForm(r.FormValue("moves")), r.FormValue("move"), cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.render(w, "play_area", state)
}

// PlayPlayerMoveHTML applies only the player's move and returns immediately,
// allowing the browser to update the board before the engine search starts.
func (server *Server) PlayPlayerMoveHTML(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	color, err := normalizeColor(r.FormValue("color"))
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.parsePlayConfigForm(r)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.applyPlayerStep(color, parseMovesForm(r.FormValue("moves")), r.FormValue("move"), cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.render(w, "play_area", state)
}

// PlayEngineMoveHTML searches and applies the engine's move.
func (server *Server) PlayEngineMoveHTML(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	color, err := normalizeColor(r.FormValue("color"))
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.parsePlayConfigForm(r)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.applyEngineStep(color, parseMovesForm(r.FormValue("moves")), cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.render(w, "play_area", state)
}

// PlayStateHTML restores an existing game and returns the play area fragment.
func (server *Server) PlayStateHTML(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	color, err := normalizeColor(r.FormValue("color"))
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.parsePlayConfigForm(r)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.restoreGame(color, parseMovesForm(r.FormValue("moves")), cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.render(w, "play_area", state)
}

// PlayNewAPI starts a new game and returns JSON. For Black it includes the
// engine's first move in the same response.
func (server *Server) PlayNewAPI(w http.ResponseWriter, r *http.Request) {
	var req playNewRequest
	if err := decodeJSON(r, &req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	color, err := normalizeColor(req.Color)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.normalizePlayConfig(req.EngineTimeMs, req.MaxDepth)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.newGameWithEngine(color, cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, state)
}

// PlayMoveAPI applies a player move, lets the engine reply and returns JSON.
func (server *Server) PlayMoveAPI(w http.ResponseWriter, r *http.Request) {
	var req playMoveRequest
	if err := decodeJSON(r, &req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	color, err := normalizeColor(req.Color)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.normalizePlayConfig(req.EngineTimeMs, req.MaxDepth)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.applyPlayerMove(color, req.Moves, req.Move, cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, state)
}

// PlayPlayerMoveAPI applies only the player's move and returns JSON.
func (server *Server) PlayPlayerMoveAPI(w http.ResponseWriter, r *http.Request) {
	var req playMoveRequest
	if err := decodeJSON(r, &req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	color, err := normalizeColor(req.Color)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.normalizePlayConfig(req.EngineTimeMs, req.MaxDepth)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.applyPlayerStep(color, req.Moves, req.Move, cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, state)
}

// PlayEngineMoveAPI searches and applies the engine's move and returns JSON.
func (server *Server) PlayEngineMoveAPI(w http.ResponseWriter, r *http.Request) {
	var req playStateRequest
	if err := decodeJSON(r, &req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	color, err := normalizeColor(req.Color)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.normalizePlayConfig(req.EngineTimeMs, req.MaxDepth)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.applyEngineStep(color, req.Moves, cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, state)
}

// PlayStateAPI restores an existing game and returns JSON.
func (server *Server) PlayStateAPI(w http.ResponseWriter, r *http.Request) {
	var req playStateRequest
	if err := decodeJSON(r, &req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	color, err := normalizeColor(req.Color)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := server.normalizePlayConfig(req.EngineTimeMs, req.MaxDepth)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	state, err := server.restoreGame(color, req.Moves, cfg)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, state)
}

func playSetupDefaults() playSetupView {
	return playSetupView{
		EngineTimeMs:    int(playEngineTime / time.Millisecond),
		MaxDepth:        playMaxDepth,
		MinEngineTimeMs: minPlayEngineTimeMs,
		MaxEngineTimeMs: maxPlayEngineTimeMs,
		MinDepth:        minPlayMaxDepth,
		MaxDepthLimit:   maxPlayMaxDepth,
	}
}

func (server *Server) playSetupError(message string) playSetupView {
	view := playSetupDefaults()
	view.Error = message
	position, err := server.newPosition(startFEN)
	if err != nil {
		server.logger.Error("failed to initialize play position", "error", err)
		return view
	}
	view.Board = buildBoard(position.Chess, false, 0, -1, -1)
	return view
}

func (server *Server) defaultPlayConfig() playConfig {
	budget := server.engineTime
	if budget <= 0 {
		budget = playEngineTime
	}
	return playConfig{
		EngineTimeMs: int(budget / time.Millisecond),
		MaxDepth:     playMaxDepth,
	}
}

func (server *Server) normalizePlayConfig(engineTimeMs, maxDepth *int) (playConfig, error) {
	cfg := server.defaultPlayConfig()
	if engineTimeMs != nil {
		if *engineTimeMs < minPlayEngineTimeMs || *engineTimeMs > maxPlayEngineTimeMs {
			return playConfig{}, fmt.Errorf("engine time must be between %d and %d ms", minPlayEngineTimeMs, maxPlayEngineTimeMs)
		}
		cfg.EngineTimeMs = *engineTimeMs
	}
	if maxDepth != nil {
		if *maxDepth < minPlayMaxDepth || *maxDepth > maxPlayMaxDepth {
			return playConfig{}, fmt.Errorf("max depth must be between %d and %d", minPlayMaxDepth, maxPlayMaxDepth)
		}
		cfg.MaxDepth = *maxDepth
	}
	return cfg, nil
}

func (server *Server) parsePlayConfigForm(r *http.Request) (playConfig, error) {
	engineTimeMs, err := parseOptionalFormInt(r.FormValue("engineTimeMs"), "engine time")
	if err != nil {
		return playConfig{}, err
	}
	maxDepth, err := parseOptionalFormInt(r.FormValue("maxDepth"), "max depth")
	if err != nil {
		return playConfig{}, err
	}
	return server.normalizePlayConfig(engineTimeMs, maxDepth)
}

func parseOptionalFormInt(raw, label string) (*int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return nil, fmt.Errorf("%s must be an integer", label)
	}
	return &value, nil
}

func normalizeColor(color string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(color)) {
	case "white", "w":
		return "white", nil
	case "black", "b":
		return "black", nil
	default:
		return "", fmt.Errorf("color must be white or black")
	}
}

func parseMovesForm(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	moves := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			moves = append(moves, part)
		}
	}
	return moves
}

func (server *Server) newGame(color string, cfg playConfig) (playState, error) {
	pos, err := server.rebuildPosition(nil)
	if err != nil {
		return playState{}, err
	}
	return server.buildPlayState(color, pos, cfg), nil
}

// newGameWithEngine starts a new game and lets the engine make the first move
// when the player chooses Black. It is used by the combined JSON API; the
// browser endpoint returns the initial board first and requests the engine move
// separately.
func (server *Server) newGameWithEngine(color string, cfg playConfig) (playState, error) {
	pos, err := server.rebuildPosition(nil)
	if err != nil {
		return playState{}, err
	}
	if sideName(pos.Chess.SideToMove) != color && !server.positionGameOver(pos) {
		server.applyEngineMove(pos, cfg)
	}
	return server.buildPlayState(color, pos, cfg), nil
}

func (server *Server) restoreGame(color string, moves []string, cfg playConfig) (playState, error) {
	pos, err := server.rebuildPosition(moves)
	if err != nil {
		return playState{}, err
	}
	return server.buildPlayState(color, pos, cfg), nil
}

func (server *Server) applyPlayerToPosition(pos *playPosition, color, moveStr string) error {
	if server.positionGameOver(pos) {
		return fmt.Errorf("the game is already over")
	}
	if sideName(pos.Chess.SideToMove) != color {
		return fmt.Errorf("it is not your turn")
	}

	move, ok := findPlayMove(pos.Chess, moveStr)
	if !ok {
		return fmt.Errorf("illegal move %q", moveStr)
	}

	pos.History = append(pos.History, pos.Chess.StateHash(pos.Keys))
	pos.Chess.MakeMove(move)
	pos.moves = append(pos.moves, move)
	pos.moveStrings = append(pos.moveStrings, moveUCI(move))
	return nil
}

// applyPlayerStep applies only the player's move. The response is returned
// immediately with the turn handed to the engine.
func (server *Server) applyPlayerStep(color string, moves []string, moveStr string, cfg playConfig) (playState, error) {
	pos, err := server.rebuildPosition(moves)
	if err != nil {
		return playState{}, err
	}
	if err := server.applyPlayerToPosition(pos, color, moveStr); err != nil {
		return playState{}, err
	}
	return server.buildPlayState(color, pos, cfg), nil
}

// applyEngineStep searches and applies the engine move for the current
// position. It rejects requests when the game is over or it is not the
// engine's turn.
func (server *Server) applyEngineStep(color string, moves []string, cfg playConfig) (playState, error) {
	pos, err := server.rebuildPosition(moves)
	if err != nil {
		return playState{}, err
	}
	if server.positionGameOver(pos) {
		return playState{}, fmt.Errorf("the game is already over")
	}
	if sideName(pos.Chess.SideToMove) == color {
		return playState{}, fmt.Errorf("it is not the engine's turn")
	}
	server.applyEngineMove(pos, cfg)
	return server.buildPlayState(color, pos, cfg), nil
}

func (server *Server) applyPlayerMove(color string, moves []string, moveStr string, cfg playConfig) (playState, error) {
	pos, err := server.rebuildPosition(moves)
	if err != nil {
		return playState{}, err
	}
	if err := server.applyPlayerToPosition(pos, color, moveStr); err != nil {
		return playState{}, err
	}
	if !server.positionGameOver(pos) {
		server.applyEngineMove(pos, cfg)
	}
	return server.buildPlayState(color, pos, cfg), nil
}

func (server *Server) rebuildPosition(moves []string) (*playPosition, error) {
	position, err := server.newPosition(startFEN)
	if err != nil {
		return nil, err
	}

	pos := &playPosition{
		Serina:      position,
		moves:       make([]engine.Move, 0, len(moves)),
		moveStrings: make([]string, 0, len(moves)),
	}

	for _, notation := range moves {
		move, ok := findPlayMove(pos.Chess, notation)
		if !ok {
			return nil, fmt.Errorf("illegal move %q in game history", notation)
		}
		pos.History = append(pos.History, pos.Chess.StateHash(pos.Keys))
		pos.Chess.MakeMove(move)
		pos.moves = append(pos.moves, move)
		pos.moveStrings = append(pos.moveStrings, moveUCI(move))
	}

	return pos, nil
}

func (server *Server) applyEngineMove(pos *playPosition, cfg playConfig) {
	moves := pos.Chess.MoveGeneration()
	if len(moves) == 0 {
		return
	}

	move := server.searchMove(pos, cfg)
	if move == (engine.Move{}) {
		return
	}

	pos.History = append(pos.History, pos.Chess.StateHash(pos.Keys))
	pos.Chess.MakeMove(move)
	pos.moves = append(pos.moves, move)
	pos.moveStrings = append(pos.moveStrings, moveUCI(move))
}

func (server *Server) searchMove(pos *playPosition, cfg playConfig) engine.Move {
	server.searchMu.Lock()
	defer server.searchMu.Unlock()

	defaults := server.defaultPlayConfig()
	if cfg.EngineTimeMs <= 0 {
		cfg.EngineTimeMs = defaults.EngineTimeMs
	}
	if cfg.MaxDepth <= 0 {
		cfg.MaxDepth = defaults.MaxDepth
	}
	if cfg.MaxDepth > maxPlayMaxDepth {
		cfg.MaxDepth = maxPlayMaxDepth
	}

	budget := time.Duration(cfg.EngineTimeMs) * time.Millisecond
	deadline := time.Now().Add(budget)
	var best engine.Move

	for depth := 1; depth <= cfg.MaxDepth; depth++ {
		if time.Now().After(deadline) {
			break
		}
		result := pos.Chess.SearchWithOptions(depth, pos.History, pos.Keys, server.tt, engine.SearchOptions{
			Stop: func() bool {
				return time.Now().After(deadline)
			},
		})
		if !result.Completed || result.Move == (engine.Move{}) {
			break
		}
		best = result.Move

		if result.Score >= engine.MateThreshold || result.Score <= -engine.MateThreshold {
			break
		}
	}

	if best == (engine.Move{}) {
		if moves := pos.Chess.MoveGeneration(); len(moves) > 0 {
			best = moves[0]
		}
	}
	return best
}

func (server *Server) positionGameOver(pos *playPosition) bool {
	if len(pos.Chess.MoveGeneration()) == 0 {
		return true
	}
	if pos.Chess.FiftyMoveRule() {
		return true
	}
	history := append(append([]int64(nil), pos.History...), pos.Chess.StateHash(pos.Keys))
	return pos.Chess.ThreeFoldRepetition(history, pos.Keys)
}

func (server *Server) buildPlayState(color string, pos *playPosition, cfg playConfig) playState {
	turn := sideName(pos.Chess.SideToMove)
	status, winner, statusText, gameOver := server.playStatus(color, pos)
	playerTurn := !gameOver && turn == color
	thinking := !gameOver && !playerTurn

	legal := map[int][]int{}
	if !gameOver {
		legal = legalDestinations(pos.Chess)
	}
	legalJSON, err := json.Marshal(legal)
	if err != nil {
		legalJSON = []byte("{}")
	}

	lastFrom, lastTo := -1, -1
	if len(pos.moves) > 0 {
		lastFrom, lastTo = moveFromTo(pos.moves[len(pos.moves)-1])
	}

	moves := append([]string{}, pos.moveStrings...)
	prefix := "w"
	if color == "black" {
		prefix = "b"
	}

	return playState{
		Color:        color,
		EngineTimeMs: cfg.EngineTimeMs,
		MaxDepth:     cfg.MaxDepth,
		ColorPrefix:  prefix,
		Moves:        moves,
		MovesAttr:    strings.Join(moves, ","),
		Legal:        legal,
		LegalJSON:    template.JS(legalJSON),
		Board:        buildBoard(pos.Chess, color == "black", 0, lastFrom, lastTo),
		Turn:         turn,
		PlayerTurn:   playerTurn,
		Thinking:     thinking,
		Status:       status,
		Winner:       winner,
		StatusText:   statusText,
		GameOver:     gameOver,
		LastFrom:     lastFrom,
		LastTo:       lastTo,
		History:      buildHistory(pos.moves),
	}
}

func (server *Server) playStatus(color string, pos *playPosition) (status, winner, text string, gameOver bool) {
	moves := pos.Chess.MoveGeneration()
	history := append(append([]int64(nil), pos.History...), pos.Chess.StateHash(pos.Keys))

	if len(moves) == 0 {
		if pos.Chess.IsChecked() {
			winner = "white"
			if pos.Chess.SideToMove == engine.White {
				winner = "black"
			}
			if winner == color {
				return "checkmate", winner, "Checkmate — you win!", true
			}
			return "checkmate", winner, "Checkmate — engine wins", true
		}
		return "stalemate", "", "Draw by stalemate", true
	}

	if pos.Chess.FiftyMoveRule() {
		return "draw", "", "Draw by fifty-move rule", true
	}
	if pos.Chess.ThreeFoldRepetition(history, pos.Keys) {
		return "draw", "", "Draw by threefold repetition", true
	}

	turn := sideName(pos.Chess.SideToMove)
	if pos.Chess.IsChecked() {
		if turn == color {
			return "check", "", "Check — your move", false
		}
		return "check", "", "Check", false
	}
	if turn == color {
		return "playing", "", "Your move", false
	}
	return "playing", "", "Engine to move", false
}

func sideName(side int) string {
	if side == engine.Black {
		return "black"
	}
	return "white"
}

func legalDestinations(chess *engine.Chess) map[int][]int {
	result := make(map[int][]int)
	for _, move := range chess.MoveGeneration() {
		from, to := moveFromTo(move)
		if !containsInt(result[from], to) {
			result[from] = append(result[from], to)
		}
	}
	for from := range result {
		sort.Ints(result[from])
	}
	return result
}

func containsInt(values []int, target int) bool {
	return slices.Contains(values, target)
}

func buildHistory(moves []engine.Move) []MovePair {
	history := make([]MovePair, 0, (len(moves)+1)/2)
	for i, move := range moves {
		display := moveDisplay(move)
		if i%2 == 0 {
			history = append(history, MovePair{Number: i/2 + 1, White: display})
		} else if len(history) > 0 {
			history[len(history)-1].Black = display
		}
	}
	return history
}

func moveDisplay(move engine.Move) string {
	switch move.Castling {
	case engine.WhiteKingSide, engine.BlackKingSide:
		return "O-O"
	case engine.WhiteQueenSide, engine.BlackQueenSide:
		return "O-O-O"
	}
	return move.String()
}

// moveUCI returns the coordinate notation used between the browser and the
// server. Castling is expressed as the king's from/to squares.
func moveUCI(move engine.Move) string {
	if move.Castling != 0 {
		from, to := moveFromTo(move)
		return engine.ToAlgebraic(from) + engine.ToAlgebraic(to)
	}
	return move.String()
}

func moveFromTo(move engine.Move) (int, int) {
	switch move.Castling {
	case engine.WhiteKingSide:
		return engine.ToIndex("e1"), engine.ToIndex("g1")
	case engine.WhiteQueenSide:
		return engine.ToIndex("e1"), engine.ToIndex("c1")
	case engine.BlackKingSide:
		return engine.ToIndex("e8"), engine.ToIndex("g8")
	case engine.BlackQueenSide:
		return engine.ToIndex("e8"), engine.ToIndex("c8")
	}
	return move.FromIndex, move.ToIndex
}

func findPlayMove(chess *engine.Chess, notation string) (engine.Move, bool) {
	notation = strings.ToLower(strings.TrimSpace(notation))
	if notation == "" {
		return engine.Move{}, false
	}
	for _, move := range chess.MoveGeneration() {
		if moveUCI(move) == notation || strings.ToLower(move.String()) == notation {
			return move, true
		}
	}
	return engine.Move{}, false
}
