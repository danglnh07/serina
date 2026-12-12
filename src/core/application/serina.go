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

func InitSerina(fen string) *Serina {
	// Import fen to chess
	chess := engine.NewChess()
	if err := chess.FEN(fen); err != nil {
		LOGGER.Error("failed to import FEN string", "error", err)
		return nil
	}

	serina := &Serina{
		Chess:   chess,
		Keys:    make([]int64, engine.KeySize),
		History: make([]int64, 256),
	}

	// Init Keys
	for i := range engine.KeySize {
		serina.Keys[i] = rand.Int63()
	}

	return serina
}
