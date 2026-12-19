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

// newSerinaWithKeys creates a position for fen using the given Zobrist keys.
// The Serina takes ownership of keys.
func newSerinaWithKeys(fen string, keys []int64) (*Serina, error) {
	chess := engine.NewChess()
	if err := chess.FEN(fen); err != nil {
		return nil, err
	}

	return &Serina{
		Chess:   chess,
		Keys:    keys,
		History: make([]int64, 0, 256),
	}, nil
}

// NewSerina creates a Serina for fen with a fresh set of Zobrist keys.
func NewSerina(fen string) (*Serina, error) {
	keys := make([]int64, engine.KeySize)
	for i := range keys {
		keys[i] = rand.Int63()
	}

	return newSerinaWithKeys(fen, keys)
}

// WithFEN creates a new position from fen using the same Zobrist keys as s.
// Reusing the keys keeps transposition table entries compatible across
// positions, and s itself is left unchanged.
func (s *Serina) WithFEN(fen string) (*Serina, error) {
	keys := append([]int64(nil), s.Keys...)
	return newSerinaWithKeys(fen, keys)
}

// InitSerina creates a Serina for fen and logs the error when the FEN is
// invalid.
func InitSerina(fen string) *Serina {
	serina, err := NewSerina(fen)
	if err != nil {
		logger.Error("failed to import FEN string", "error", err)
		return nil
	}
	return serina
}
