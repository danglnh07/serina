package web

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"
)

const (
	startFEN         = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	maxPerftDepth    = 8
	defaultPerfDepth = 4
)

type boardData struct {
	Board BoardView
	Error string
}

type perftRow struct {
	Move  string
	Nodes int
}

type perftResult struct {
	FEN     string
	Depth   int
	Total   int
	Rows    []perftRow
	Elapsed string
	Error   string
}

type perftPageData struct {
	FEN       string
	Depth     int
	BoardData boardData
}

type perftRequest struct {
	FEN   string `json:"fen"`
	Depth int    `json:"depth"`
}

type perftAPIResponse struct {
	FEN       string         `json:"fen"`
	Depth     int            `json:"depth"`
	Total     int            `json:"total"`
	Divide    map[string]int `json:"divide"`
	ElapsedMS int64          `json:"elapsedMs"`
}

// PerftPage renders the Perft tool page.
func (server *Server) PerftPage(w http.ResponseWriter, r *http.Request) {
	board, err := server.buildBoardFromFEN(startFEN)
	data := perftPageData{
		FEN:       startFEN,
		Depth:     defaultPerfDepth,
		BoardData: boardData{Board: board, Error: errorText(err)},
	}
	server.renderPage(w, "perft_page", "Perft · Serina", "perft", data)
}

// PerftBoardHTML renders just the board for a FEN string (HTMX fragment).
func (server *Server) PerftBoardHTML(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	fen := r.FormValue("fen")
	board, err := server.buildBoardFromFEN(fen)
	server.render(w, "perft_board", boardData{Board: board, Error: errorText(err)})
}

// PerftRunHTML runs perft and renders the result panel (HTMX fragment).
func (server *Server) PerftRunHTML(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	fen := r.FormValue("fen")
	depth, err := strconv.Atoi(r.FormValue("depth"))
	if err != nil {
		server.render(w, "perft_result", perftResult{Error: "depth must be an integer"})
		return
	}

	result, err := server.runPerft(fen, depth)
	if err != nil {
		server.render(w, "perft_result", perftResult{Error: err.Error()})
		return
	}
	server.render(w, "perft_result", result)
}

// PerftAPI runs perft and returns JSON.
func (server *Server) PerftAPI(w http.ResponseWriter, r *http.Request) {
	var req perftRequest
	if err := decodeJSON(r, &req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	start := time.Now()
	divide, total, err := server.computePerft(req.FEN, req.Depth)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	server.WriteJSON(w, http.StatusOK, perftAPIResponse{
		FEN:       normalizedFEN(req.FEN),
		Depth:     req.Depth,
		Total:     total,
		Divide:    divide,
		ElapsedMS: time.Since(start).Milliseconds(),
	})
}

func (server *Server) runPerft(fen string, depth int) (perftResult, error) {
	start := time.Now()
	divide, total, err := server.computePerft(fen, depth)
	if err != nil {
		return perftResult{}, err
	}

	moves := make([]string, 0, len(divide))
	for move := range divide {
		moves = append(moves, move)
	}
	sort.Strings(moves)

	rows := make([]perftRow, 0, len(moves))
	for _, move := range moves {
		rows = append(rows, perftRow{Move: move, Nodes: divide[move]})
	}

	return perftResult{
		FEN:     normalizedFEN(fen),
		Depth:   depth,
		Total:   total,
		Rows:    rows,
		Elapsed: time.Since(start).Round(time.Millisecond).String(),
	}, nil
}

func (server *Server) computePerft(fen string, depth int) (map[string]int, int, error) {
	if fen == "" {
		fen = startFEN
	}
	if depth < 1 {
		return nil, 0, fmt.Errorf("depth must be at least 1")
	}
	if depth > maxPerftDepth {
		return nil, 0, fmt.Errorf("depth must be at most %d", maxPerftDepth)
	}

	position, err := server.newPosition(fen)
	if err != nil {
		return nil, 0, err
	}

	divide, total := position.Chess.FastPerft(depth, position.Keys)
	return divide, total, nil
}

func (server *Server) buildBoardFromFEN(fen string) (BoardView, error) {
	if fen == "" {
		fen = startFEN
	}
	position, err := server.newPosition(fen)
	if err != nil {
		return BoardView{}, err
	}
	return buildBoard(position.Chess, false, 0, -1, -1), nil
}

func normalizedFEN(fen string) string {
	if fen == "" {
		return startFEN
	}
	return fen
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
