package web

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"net/http"
	"strconv"
	"strings"

	"serina/src/core/engine"
)

type devShiftButton struct {
	Label     string
	Direction int
	Amount    int
}

var devShiftButtons = []devShiftButton{
	{"Rank <<", engine.Rank, 1},
	{"Rank >>", engine.Rank, -1},
	{"File <<", engine.File, 1},
	{"File >>", engine.File, -1},
	{"Diagonal <<", engine.Diagonal, 1},
	{"Diagonal >>", engine.Diagonal, -1},
	{"Anti-diag <<", engine.AntiDiagonal, 1},
	{"Anti-diag >>", engine.AntiDiagonal, -1},
}

type devView struct {
	Value    string
	Hex      string
	SetCount int
	Board    BoardView
	Buttons  []devShiftButton
	Error    string
}

type devAPIRequest struct {
	Value     json.RawMessage `json:"value"`
	Operation string          `json:"operation"`
	Direction int             `json:"direction"`
	Amount    int             `json:"amount"`
	Index     int             `json:"index"`
}

type devAPIResponse struct {
	Value   string   `json:"value"`
	Hex     string   `json:"hex"`
	SetBits []int    `json:"setBits"`
	Squares []string `json:"squares"`
}

// DevelopmentPage renders the bitboard development tool.
func (server *Server) DevelopmentPage(w http.ResponseWriter, r *http.Request) {
	server.renderPage(w, "development_page", "Development · Serina", "development", newDevView(0))
}

// DevelopmentHTML applies one operation from a form and returns the updated
// panel as an HTMX fragment.
func (server *Server) DevelopmentHTML(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	raw := r.FormValue("value")
	value, err := parseUint64(raw)
	if err != nil {
		server.render(w, "dev_panel", devErrorView(raw, err.Error()))
		return
	}

	direction, _ := strconv.Atoi(r.FormValue("direction"))
	amount, _ := strconv.Atoi(r.FormValue("amount"))
	index, _ := strconv.Atoi(r.FormValue("index"))

	updated, err := applyDevelopment(value, r.FormValue("operation"), direction, amount, index)
	if err != nil {
		server.render(w, "dev_panel", devErrorView(raw, err.Error()))
		return
	}
	server.render(w, "dev_panel", newDevView(updated))
}

// DevelopmentAPI applies one operation and returns the new value as JSON.
func (server *Server) DevelopmentAPI(w http.ResponseWriter, r *http.Request) {
	var req devAPIRequest
	if err := decodeJSON(r, &req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	value, err := decodeUint64JSON(req.Value)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := applyDevelopment(value, req.Operation, req.Direction, req.Amount, req.Index)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	bits := engine.SetBits(updated)
	squares := make([]string, 0, len(bits))
	for _, index := range bits {
		squares = append(squares, engine.ToAlgebraic(index))
	}

	server.WriteJSON(w, http.StatusOK, devAPIResponse{
		Value:   strconv.FormatUint(updated, 10),
		Hex:     fmt.Sprintf("0x%016x", updated),
		SetBits: bits,
		Squares: squares,
	})
}

func newDevView(value uint64) devView {
	return devView{
		Value:    strconv.FormatUint(value, 10),
		Hex:      fmt.Sprintf("0x%016x", value),
		SetCount: bits.OnesCount64(value),
		Board:    buildBoard(nil, false, value, -1, -1),
		Buttons:  devShiftButtons,
	}
}

func devErrorView(raw, message string) devView {
	return devView{
		Value:   raw,
		Hex:     "—",
		Board:   buildBoard(nil, false, 0, -1, -1),
		Buttons: devShiftButtons,
		Error:   message,
	}
}

func applyDevelopment(value uint64, operation string, direction, amount, index int) (uint64, error) {
	switch operation {
	case "", "set":
		return value, nil
	case "toggle":
		if !engine.IsValidIndex(index) {
			return 0, fmt.Errorf("square index must be between 0 and 63")
		}
		engine.ToggleBit(index, &value)
		return value, nil
	case "shift":
		switch direction {
		case engine.Rank, engine.File, engine.Diagonal, engine.AntiDiagonal:
		default:
			return 0, fmt.Errorf("invalid direction %d", direction)
		}
		if amount == 0 {
			amount = 1
		}
		if amount > 0 {
			return value << uint(direction), nil
		}
		return value >> uint(direction), nil
	case "flip":
		return engine.FlipBoardThroughHorizontalAxis(value), nil
	default:
		return 0, fmt.Errorf("unknown operation %q", operation)
	}
}

func parseUint64(raw string) (uint64, error) {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, "_", ""))
	if raw == "" {
		return 0, fmt.Errorf("value is required")
	}

	base := 10
	switch {
	case strings.HasPrefix(raw, "0x"), strings.HasPrefix(raw, "0X"):
		base = 16
		raw = raw[2:]
	case strings.HasPrefix(raw, "0b"), strings.HasPrefix(raw, "0B"):
		base = 2
		raw = raw[2:]
	}

	value, err := strconv.ParseUint(raw, base, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid unsigned 64-bit integer")
	}
	return value, nil
}

func decodeUint64JSON(raw json.RawMessage) (uint64, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, fmt.Errorf("value is required")
	}

	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return parseUint64(text)
	}

	var value uint64
	if err := json.Unmarshal(raw, &value); err == nil {
		return value, nil
	}
	return 0, fmt.Errorf("value must be an unsigned 64-bit integer or a string containing one")
}
