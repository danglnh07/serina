package engine

import (
	"fmt"
	"slices"
	"testing"
)

func TestChess_VictimValue(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		move string
		want int
	}{
		{
			name: "PawnTakesQueen",
			fen:  "4k3/8/8/3q4/4P3/8/8/3QK3 w - - 0 1",
			move: "e4d5",
			want: material[WhiteQueen],
		},
		{
			name: "QueenTakesQueen",
			fen:  "4k3/8/8/3q4/4P3/8/8/3QK3 w - - 0 1",
			move: "d1d5",
			want: material[WhiteQueen],
		},
		{
			name: "EnPassantTakesPawn",
			fen:  "4k3/8/8/3Pp3/8/8/8/4K3 w - e6 0 1",
			move: "d5e6",
			want: material[WhitePawn],
		},
		{
			name: "QuietMove",
			fen:  "4k3/8/8/3q4/4P3/8/8/3QK3 w - - 0 1",
			move: "d1d2",
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := newSearchTestChess(t, tt.fen)
			move := NewMove(chess, tt.move)
			if move == (Move{}) {
				t.Fatalf("NewMove(%q) returned an empty move", tt.move)
			}

			if got := chess.victimValue(move); got != tt.want {
				t.Errorf("victimValue(%q) = %d, want %d", tt.move, got, tt.want)
			}
		})
	}
}

func TestChess_VictimValueDoesNotCountOwnPiece(t *testing.T) {
	chess := newSearchTestChess(t, "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1")
	move := Move{FromBoard: WhiteKing, ToBoard: WhiteKing, FromIndex: toIndex("e1"), ToIndex: toIndex("e2")}

	if got := chess.victimValue(move); got != 0 {
		t.Errorf("victimValue() on a square with a friendly piece = %d, want 0", got)
	}
}

func TestChess_IsQuietMove(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		move string
		want bool
	}{
		{
			name: "Quiet",
			fen:  "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			move: "g1f3",
			want: true,
		},
		{
			name: "Capture",
			fen:  "4k3/8/8/3q4/4P3/8/8/3QK3 w - - 0 1",
			move: "e4d5",
			want: false,
		},
		{
			name: "Promotion",
			fen:  "4k3/P7/8/8/8/8/8/4K3 w - - 0 1",
			move: "a7a8q",
			want: false,
		},
		{
			name: "Castling",
			fen:  "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			move: "O-O",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := newSearchTestChess(t, tt.fen)
			move := NewMove(chess, tt.move)
			if move == (Move{}) {
				t.Fatalf("NewMove(%q) returned an empty move", tt.move)
			}

			if got := chess.isQuietMove(move); got != tt.want {
				t.Errorf("isQuietMove(%q) = %v, want %v", tt.move, got, tt.want)
			}
		})
	}
}

func TestChess_MoveOrderScore(t *testing.T) {
	t.Run("TTMoveIsFirst", func(t *testing.T) {
		chess := newSearchTestChess(t, "4k3/8/8/3q4/4P3/8/8/3QK3 w - - 0 1")
		state := &searchState{}
		ttMove := NewMove(chess, "d1d2")
		capture := NewMove(chess, "e4d5")

		if got := chess.moveOrderScore(ttMove, ttMove, state, 0); got != orderTTMove {
			t.Errorf("TT move score = %d, want %d", got, orderTTMove)
		}
		if got := chess.moveOrderScore(capture, ttMove, state, 0); got >= orderTTMove {
			t.Errorf("capture score = %d, want less than TT move %d", got, orderTTMove)
		}
	})

	t.Run("Promotion", func(t *testing.T) {
		chess := newSearchTestChess(t, "4k3/P7/8/8/8/8/8/4K3 w - - 0 1")
		state := &searchState{}

		queen := NewMove(chess, "a7a8q")
		knight := NewMove(chess, "a7a8n")
		wantQueen := orderPromotion + 10*material[WhiteQueen]
		wantKnight := orderPromotion + 10*material[WhiteKnight]

		if got := chess.moveOrderScore(queen, Move{}, state, 0); got != wantQueen {
			t.Errorf("queen promotion score = %d, want %d", got, wantQueen)
		}
		if got := chess.moveOrderScore(knight, Move{}, state, 0); got != wantKnight {
			t.Errorf("knight promotion score = %d, want %d", got, wantKnight)
		}
		if wantKnight >= wantQueen {
			t.Errorf("knight promotion score %d is not below queen promotion score %d", wantKnight, wantQueen)
		}
	})

	t.Run("MVVLVA", func(t *testing.T) {
		chess := newSearchTestChess(t, "4k3/8/8/3q4/4P3/8/8/3QK3 w - - 0 1")
		state := &searchState{}

		pawnTakesQueen := NewMove(chess, "e4d5")
		queenTakesQueen := NewMove(chess, "d1d5")

		pawnScore := chess.moveOrderScore(pawnTakesQueen, Move{}, state, 0)
		queenScore := chess.moveOrderScore(queenTakesQueen, Move{}, state, 0)

		wantPawn := orderCapture + 10*material[WhiteQueen] - material[WhitePawn]
		wantQueen := orderCapture + 10*material[WhiteQueen] - material[WhiteQueen]
		if pawnScore != wantPawn {
			t.Errorf("PxQ score = %d, want %d", pawnScore, wantPawn)
		}
		if queenScore != wantQueen {
			t.Errorf("QxQ score = %d, want %d", queenScore, wantQueen)
		}
		if pawnScore <= queenScore {
			t.Errorf("PxQ score %d is not above QxQ score %d", pawnScore, queenScore)
		}
	})

	t.Run("EnPassantIsACapture", func(t *testing.T) {
		chess := newSearchTestChess(t, "4k3/8/8/3Pp3/8/8/8/4K3 w - e6 0 1")
		state := &searchState{}
		move := NewMove(chess, "d5e6")

		want := orderCapture + 10*material[WhitePawn] - material[WhitePawn]
		if got := chess.moveOrderScore(move, Move{}, state, 0); got != want {
			t.Errorf("en passant score = %d, want %d", got, want)
		}
	})

	t.Run("Castling", func(t *testing.T) {
		chess := newSearchTestChess(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")
		state := &searchState{}
		move := NewMove(chess, "O-O")

		if got := chess.moveOrderScore(move, Move{}, state, 0); got != orderCastle {
			t.Errorf("castling score = %d, want %d", got, orderCastle)
		}
	})

	t.Run("Killers", func(t *testing.T) {
		chess := newSearchTestChess(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
		state := &searchState{}
		first := NewMove(chess, "g1f3")
		second := NewMove(chess, "b1c3")

		state.recordCutoff(chess, first, 3, 2)
		state.recordCutoff(chess, second, 3, 2)

		if got := chess.moveOrderScore(first, Move{}, state, 2); got != orderKillerSecond {
			t.Errorf("first killer score = %d, want %d", got, orderKillerSecond)
		}
		if got := chess.moveOrderScore(second, Move{}, state, 2); got != orderKillerFirst {
			t.Errorf("second killer score = %d, want %d", got, orderKillerFirst)
		}

		// Re-recording the current killer must not push it to second place.
		state.recordCutoff(chess, second, 3, 2)
		if got := chess.moveOrderScore(second, Move{}, state, 2); got != orderKillerFirst {
			t.Errorf("re-recorded killer score = %d, want %d", got, orderKillerFirst)
		}
	})

	t.Run("History", func(t *testing.T) {
		chess := newSearchTestChess(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
		state := &searchState{}
		move := NewMove(chess, "a2a3")

		state.history[0][move.FromIndex][move.ToIndex] = 5_000
		if got := chess.moveOrderScore(move, Move{}, state, 0); got != 5_000 {
			t.Errorf("history score = %d, want 5000", got)
		}

		// History is capped below the killers so it can never outrank them.
		state.history[0][move.FromIndex][move.ToIndex] = orderHistoryMax + 1
		if got := chess.moveOrderScore(move, Move{}, state, 0); got != orderHistoryMax {
			t.Errorf("capped history score = %d, want %d", got, orderHistoryMax)
		}
	})

	t.Run("OrdinaryQuietMove", func(t *testing.T) {
		chess := newSearchTestChess(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
		state := &searchState{}
		move := NewMove(chess, "a2a3")

		if got := chess.moveOrderScore(move, Move{}, state, 0); got != 0 {
			t.Errorf("quiet move score = %d, want 0", got)
		}
	})
}

func TestChess_RecordCutoff(t *testing.T) {
	startFEN := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

	t.Run("QuietMoveUpdatesBothTables", func(t *testing.T) {
		chess := newSearchTestChess(t, startFEN)
		state := &searchState{}
		move := NewMove(chess, "g1f3")

		state.recordCutoff(chess, move, 4, 3)

		if state.killers[3][0] != move {
			t.Errorf("killers[3][0] = %v, want %v", state.killers[3][0], move)
		}
		if got := state.history[0][move.FromIndex][move.ToIndex]; got != 16 {
			t.Errorf("history = %d, want 16 (depth 4 squared)", got)
		}
	})

	t.Run("CaptureIsIgnored", func(t *testing.T) {
		chess := newSearchTestChess(t, "4k3/8/8/3q4/4P3/8/8/3QK3 w - - 0 1")
		state := &searchState{}
		move := NewMove(chess, "e4d5")

		state.recordCutoff(chess, move, 4, 3)

		if state.killers[3][0] != (Move{}) {
			t.Errorf("killers[3][0] = %v, want no killer", state.killers[3][0])
		}
		if got := state.history[0][move.FromIndex][move.ToIndex]; got != 0 {
			t.Errorf("history = %d, want 0 for a capture", got)
		}
	})

	t.Run("PromotionIsIgnored", func(t *testing.T) {
		chess := newSearchTestChess(t, "4k3/P7/8/8/8/8/8/4K3 w - - 0 1")
		state := &searchState{}
		move := NewMove(chess, "a7a8q")

		state.recordCutoff(chess, move, 4, 3)

		if state.killers[3][0] != (Move{}) {
			t.Errorf("killers[3][0] = %v, want no killer", state.killers[3][0])
		}
	})

	t.Run("NilStateIsSafe", func(t *testing.T) {
		chess := newSearchTestChess(t, startFEN)
		var state *searchState
		state.recordCutoff(chess, NewMove(chess, "g1f3"), 4, 3)
	})

	t.Run("PlyOutsideBufferIsSafe", func(t *testing.T) {
		chess := newSearchTestChess(t, startFEN)
		state := &searchState{}
		move := NewMove(chess, "g1f3")

		// Must not panic even though the ply is beyond the killer buffer.
		state.recordCutoff(chess, move, 4, maxOrderPly)
	})
}

// TestChess_Search_MoveOrderingDoesNotChangeScore checks that ordering only
// reorders the tree. searchState nil disables the killer/history ordering and
// keeps just the transposition-table first move, which is the previous
// behaviour, so both searches must return the same score.
func TestChess_Search_MoveOrderingDoesNotChangeScore(t *testing.T) {
	keys := testKeys()
	positions := []struct {
		name string
		fen  string
	}{
		{"Start", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"},
		{"Kiwipete", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"},
		{"MateInOne", "6k1/5ppp/8/8/8/8/5PPP/4R1K1 w - - 0 1"},
		{"BlackToMove", "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1"},
	}

	for _, position := range positions {
		for _, depth := range []int{1, 2, 3, 4} {
			name := fmt.Sprintf("%s/depth=%d", position.name, depth)
			t.Run(name, func(t *testing.T) {
				chess := newSearchTestChess(t, position.fen)

				wantScore, _, completed := chess.negamax(depth, 0, -Infinity, Infinity, nil, keys, nil, nil)
				if !completed {
					t.Fatal("unordered reference search did not complete")
				}

				gotScore, gotMove := chess.Search(depth, nil, keys, nil)
				if gotScore != wantScore {
					t.Errorf("ordered score = %d, want %d", gotScore, wantScore)
				}
				if gotMove != (Move{}) {
					legal := slices.Contains(chess.MoveGeneration(), gotMove)
					if !legal {
						t.Errorf("ordered search returned illegal move %v", gotMove)
					}
				}
			})
		}
	}
}

// TestChess_Search_MoveOrderingNodeCount is a regression guard. Before ordering,
// the start position at depth 5 visited about 199k nodes; ordering cuts that by
// an order of magnitude, which is what makes depth 5-6 affordable at blitz.
func TestChess_Search_MoveOrderingNodeCount(t *testing.T) {
	keys := testKeys()
	chess := newSearchTestChess(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")

	result := chess.SearchWithOptions(5, nil, keys, nil, SearchOptions{})
	if !result.Completed {
		t.Fatal("SearchWithOptions() did not complete")
	}

	t.Logf("depth 5 nodes = %d", result.Nodes)
	if result.Nodes >= 100_000 {
		t.Errorf("depth 5 nodes = %d, want fewer than 100000 after move ordering", result.Nodes)
	}
}
