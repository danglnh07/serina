package serina

import (
	"math/rand"

	"serina/src/core/engine"
)

type Serina struct {
	Chess   *engine.Chess
	Keys    []int64
	History []int64
}

// NewSerina creates a Serina for fen with a fresh set of Zobrist keys.
func NewSerina(fen string) (*Serina, error) {
	// Import fen to chess
	chess := engine.NewChess()
	if err := chess.FEN(fen); err != nil {
		return nil, err
	}

	serina := &Serina{
		Chess:   chess,
		Keys:    make([]int64, engine.KeySize),
		History: make([]int64, 0, 256),
	}

	// Init Keys
	for i := range engine.KeySize {
		serina.Keys[i] = rand.Int63()
	}

	return serina, nil
}

// InitSerina creates a Serina for fen and logs the error when the FEN is
// invalid.
func InitSerina(fen string) *Serina {
	serina, err := NewSerina(fen)
	if err != nil {
		LOGGER.Error("failed to import FEN string", "error", err)
		return nil
	}
	return serina
}
