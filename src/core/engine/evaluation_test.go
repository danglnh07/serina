package engine

import "testing"

func TestChess_evaluate(t *testing.T) {
	tests := []struct {
		name          string
		fen           string
		wantWhite     int
		wantSideScore int
	}{
		{
			"Evaluate_EqualStartPosition",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			0,
			0,
		},
		{
			"Evaluate_WhiteQueenUp_WhiteToMove",
			"7k/8/8/8/8/8/8/1Q5K w - - 0 1",
			890,
			890,
		},
		{
			"Evaluate_WhiteQueenUp_BlackToMove",
			"7k/8/8/8/8/8/8/1Q5K b - - 0 1",
			890,
			-890,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := newSearchTestChess(t, tt.fen)

			if got := chess.evaluate(); got != tt.wantSideScore {
				t.Errorf("evaluate() = %d, want %d", got, tt.wantSideScore)
			}
		})
	}
}
