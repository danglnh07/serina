package engine_test

import (
	"math/rand"
	"os"
	"testing"

	"serina/src/core/engine"
)

var keys = make([]int64, engine.KeySize)

func TestMain(m *testing.M) {
	for i := range engine.KeySize {
		keys[i] = rand.Int63()
	}

	os.Exit(m.Run())
}

func TestChess_Perft(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		depth int
		tt    engine.TranspositionTable[engine.PerftEntry]
		want  int
	}{
		{
			"Perft_Default_Position_Success",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			4,
			engine.NewPerftTranspositionTable(20),
			197281,
		},
		{
			"Perft_Kiwipete_Success",
			"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq -",
			3,
			engine.NewPerftTranspositionTable(20),
			97862,
		},
		{
			"Perft_CPW_Position_3_Success",
			"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
			4,
			engine.NewPerftTranspositionTable(20),
			43238,
		},
		{
			"Perft_CPW_Position_4_Success",
			"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
			4,
			engine.NewPerftTranspositionTable(20),
			422333,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := engine.NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("Perft() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.Perft(tt.depth, tt.tt, keys)
			if tt.want != got {
				t.Errorf("Perft() = %v, want %v", got, tt.want)
			}
		})
	}
}
