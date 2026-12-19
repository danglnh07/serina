package web

import "serina/src/core/engine"

var (
	pieceSymbols = [12]string{"P", "R", "N", "B", "Q", "K", "p", "r", "n", "b", "q", "k"}
	pieceClasses = [12]string{
		"w-pawn", "w-rook", "w-knight", "w-bishop", "w-queen", "w-king",
		"b-pawn", "b-rook", "b-knight", "b-bishop", "b-queen", "b-king",
	}
)

// SquareView is the presentation data for one square of a board.
type SquareView struct {
	Index      int
	Name       string
	Piece      string
	PieceClass string
	Color      string
	Light      bool
	Highlight  bool
	LastMove   bool
	FileLabel  string
	RankLabel  string
}

// BoardView is the presentation data for a chessboard.
type BoardView struct {
	Squares []SquareView
	Flipped bool
}

// buildBoard renders the current position. highlight marks extra squares (used
// by the development tool), while lastFrom/lastTo mark the previous move.
func buildBoard(chess *engine.Chess, flipped bool, highlight uint64, lastFrom, lastTo int) BoardView {
	indices := make([]int, 0, 64)
	if flipped {
		for i := range 64 {
			indices = append(indices, i)
		}
	} else {
		for i := 63; i >= 0; i-- {
			indices = append(indices, i)
		}
	}

	squares := make([]SquareView, 0, 64)
	for displayPos, index := range indices {
		piece := chess.PieceAt(index)
		square := SquareView{
			Index:     index,
			Name:      engine.ToAlgebraic(index),
			Highlight: engine.IsPieceAtIndex(highlight, index),
			LastMove:  index == lastFrom || index == lastTo,
		}
		// A1 is dark. On the engine board a1 is index 7, so the file and
		// rank parity decides the square colour.
		file := engine.GetFileIndex(index)
		rank := engine.GetRankIndex(index)
		square.Light = (file+rank)%2 == 1

		if piece >= 0 {
			square.Piece = pieceSymbols[piece]
			square.PieceClass = pieceClasses[piece]
			if piece < engine.BlackPawn {
				square.Color = "white"
			} else {
				square.Color = "black"
			}
		}

		// Coordinates are drawn on the left column and the bottom row of the
		// displayed board. They follow the orientation automatically.
		if displayPos/8 == 7 {
			square.FileLabel = square.Name[:1]
		}
		if displayPos%8 == 0 {
			square.RankLabel = square.Name[1:]
		}

		squares = append(squares, square)
	}

	return BoardView{Squares: squares, Flipped: flipped}
}
