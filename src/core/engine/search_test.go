package engine

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

// testKeys returns a deterministic set of Zobrist keys for search tests.
func testKeys() []int64 {
	keys := make([]int64, KeySize)
	rnd := rand.New(rand.NewSource(1))
	for i := range keys {
		keys[i] = rnd.Int63()
	}
	return keys
}

func newSearchTestChess(t *testing.T, fen string) *Chess {
	t.Helper()

	chess := NewChess()
	if err := chess.FEN(fen); err != nil {
		t.Fatalf("FEN() failed: %v", err)
	}
	return chess
}

func TestChess_Search_Terminal(t *testing.T) {
	keys := testKeys()
	tests := []struct {
		name      string
		fen       string
		depth     int
		wantScore int
		wantMove  string
	}{
		{
			// Re8# is available immediately. The mate occurs at the child
			// node, which is exactly the search horizon, so this also checks
			// that terminal positions are detected before the depth check.
			"MateInOne",
			"6k1/5ppp/8/8/8/8/5PPP/4R1K1 w - - 0 1",
			1,
			Mate - 1,
			"e1e8",
		},
		{
			// The same mate from Black's side, to exercise Black move
			// generation and move application in the search.
			"BlackMateInOne",
			"4r1k1/5ppp/8/8/8/8/5PPP/6K1 b - - 0 1",
			1,
			Mate - 1,
			"e8e1",
		},
		{
			"CheckmatedAtRoot",
			"4R1k1/5ppp/8/8/8/8/5PPP/6K1 b - - 0 1",
			1,
			-Mate,
			"",
		},
		{
			"StalemateAtRoot",
			"7k/5Q2/6K1/8/8/8/8/8 b - - 0 1",
			1,
			0,
			"",
		},
		{
			"FiftyMoveDraw",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 100 1",
			1,
			0,
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := newSearchTestChess(t, tt.fen)
			score, move := chess.Search(tt.depth, nil, keys, nil)

			if score != tt.wantScore {
				t.Errorf("Search() score = %d, want %d", score, tt.wantScore)
			}
			if tt.wantMove == "" {
				if move != (Move{}) {
					t.Errorf("Search() move = %v, want no move", move)
				}
			} else if move.String() != tt.wantMove {
				t.Errorf("Search() move = %q, want %q", move.String(), tt.wantMove)
			}
		})
	}
}

func TestChess_Search_ThreefoldRepetition(t *testing.T) {
	keys := testKeys()
	chess := newSearchTestChess(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")

	// Knight shuffle: after eight plies the initial position appears for the
	// third time (once at ply 0, once at ply 4, once at ply 8).
	history := []int64{chess.hash(keys)}
	shuffle := []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6", "f3g1", "f6g8"}
	for _, notation := range shuffle {
		move := NewMove(chess, notation)
		if move == (Move{}) {
			t.Fatalf("NewMove(%q) returned an empty move", notation)
		}
		chess.MakeMove(move)
		history = append(history, chess.hash(keys))
	}

	// Pass the history before the current position; Search appends the current
	// position itself.
	historyBeforeCurrent := history[:len(history)-1]
	score, move := chess.Search(2, historyBeforeCurrent, keys, nil)
	if score != 0 {
		t.Errorf("Search() score = %d, want 0 for a threefold repetition", score)
	}
	if move != (Move{}) {
		t.Errorf("Search() move = %v, want no move for a draw", move)
	}

	// A repetition draw must still be detected before the transposition table
	// is consulted.
	tt := NewSearchTranspositionTable(14)
	score, move = chess.Search(2, historyBeforeCurrent, keys, tt)
	if score != 0 {
		t.Errorf("Search() with TT score = %d, want 0 for a threefold repetition", score)
	}
	if move != (Move{}) {
		t.Errorf("Search() with TT move = %v, want no move for a draw", move)
	}
}

func TestChess_SearchWithOptions(t *testing.T) {
	keys := testKeys()
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

	t.Run("Completes", func(t *testing.T) {
		chess := newSearchTestChess(t, fen)
		wantScore, wantMove := chess.Search(2, nil, keys, nil)

		result := chess.SearchWithOptions(2, nil, keys, nil, SearchOptions{})
		if !result.Completed {
			t.Fatal("SearchWithOptions() Completed = false, want true")
		}
		if result.Score != wantScore {
			t.Errorf("SearchWithOptions() score = %d, want %d", result.Score, wantScore)
		}
		if result.Move != wantMove {
			t.Errorf("SearchWithOptions() move = %v, want %v", result.Move, wantMove)
		}
		if result.Nodes == 0 {
			t.Error("SearchWithOptions() visited no nodes")
		}
	})

	t.Run("StopsImmediately", func(t *testing.T) {
		chess := newSearchTestChess(t, fen)
		result := chess.SearchWithOptions(5, nil, keys, nil, SearchOptions{
			Stop: func() bool { return true },
		})

		if result.Completed {
			t.Error("SearchWithOptions() Completed = true, want false")
		}
		if result.Move != (Move{}) {
			t.Errorf("SearchWithOptions() move = %v, want no move", result.Move)
		}
		if result.Nodes != 1 {
			t.Errorf("SearchWithOptions() nodes = %d, want 1", result.Nodes)
		}
	})

	t.Run("StopsDuringSearch", func(t *testing.T) {
		chess := newSearchTestChess(t, fen)
		calls := 0

		result := chess.SearchWithOptions(5, nil, keys, nil, SearchOptions{
			Stop: func() bool {
				calls++
				return calls > 10
			},
		})

		if result.Completed {
			t.Error("SearchWithOptions() Completed = true, want false")
		}
		if result.Move != (Move{}) {
			t.Errorf("SearchWithOptions() move = %v, want no move", result.Move)
		}
		if result.Nodes <= 10 {
			t.Errorf("SearchWithOptions() nodes = %d, want more than 10", result.Nodes)
		}
	})
}

func TestTTScoreAdjustment(t *testing.T) {
	tests := []struct {
		name     string
		score    int
		ply      int
		stored   int
		probePly int
		want     int
	}{
		{"WinningMate_SamePly", Mate - 5, 2, Mate - 3, 2, Mate - 5},
		{"WinningMate_DifferentPly", Mate - 5, 2, Mate - 3, 0, Mate - 3},
		{"WinningMate_Threshold", MateThreshold, 2, MateThreshold + 2, 2, MateThreshold},
		{"NormalScore_BelowThreshold", MateThreshold - 1, 2, MateThreshold - 1, 0, MateThreshold - 1},
		{"LosingMate_SamePly", -Mate + 5, 2, -Mate + 3, 2, -Mate + 5},
		{"LosingMate_DifferentPly", -Mate + 5, 2, -Mate + 3, 0, -Mate + 3},
		{"LosingMate_Threshold", -MateThreshold, 2, -MateThreshold - 2, 2, -MateThreshold},
		{"NormalScore_AboveNegativeThreshold", -MateThreshold + 1, 2, -MateThreshold + 1, 0, -MateThreshold + 1},
		{"NormalScore", 123, 2, 123, 0, 123},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored := ttStorageScore(tt.score, tt.ply)
			if stored != tt.stored {
				t.Errorf("ttStorageScore(%d, %d) = %d, want %d", tt.score, tt.ply, stored, tt.stored)
			}
			if got := ttSearchScore(stored, tt.probePly); got != tt.want {
				t.Errorf("ttSearchScore(%d, %d) = %d, want %d", stored, tt.probePly, got, tt.want)
			}
		})
	}
}

func TestChess_Search_TranspositionTable(t *testing.T) {
	keys := testKeys()
	positions := []struct {
		name string
		fen  string
	}{
		{"Start", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"},
		{"Kiwipete", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"},
		{"MateInOne", "6k1/5ppp/8/8/8/8/5PPP/4R1K1 w - - 0 1"},
	}

	for _, position := range positions {
		for _, depth := range []int{1, 2, 3} {
			name := fmt.Sprintf("%s/depth=%d", position.name, depth)
			t.Run(name, func(t *testing.T) {
				withoutTT := newSearchTestChess(t, position.fen)
				wantScore, _ := withoutTT.Search(depth, nil, keys, nil)

				withTT := newSearchTestChess(t, position.fen)
				tt := NewSearchTranspositionTable(14)
				gotScore, _ := withTT.Search(depth, nil, keys, tt)
				if gotScore != wantScore {
					t.Errorf("Search() with TT score = %d, want %d", gotScore, wantScore)
				}

				// Search again with the same table. This must take the exact
				// root entry stored by the first search and return the same
				// value and a legal move.
				againScore, againMove := withTT.Search(depth, nil, keys, tt)
				if againScore != wantScore {
					t.Errorf("Search() with warm TT score = %d, want %d", againScore, wantScore)
				}
				if againMove != (Move{}) {
					legal := slices.Contains(withTT.MoveGeneration(), againMove)
					if !legal {
						t.Errorf("Search() with warm TT returned illegal move %v", againMove)
					}
				}
			})
		}
	}
}

func TestChess_Negamax_TTBounds(t *testing.T) {
	keys := testKeys()
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

	tests := []struct {
		name       string
		bound      ttBound
		entryScore int
		alpha      int
		beta       int
		wantCutoff bool
		wantScore  int
	}{
		{"Exact", ttExact, 123, -Infinity, Infinity, true, 123},
		{"LowerCutoff", ttLower, 100, 0, 50, true, 100},
		{"LowerNoCutoff", ttLower, 40, 0, 50, false, 0},
		{"UpperCutoff", ttUpper, 100, 150, 200, true, 100},
		{"UpperNoCutoff", ttUpper, 160, 150, 200, false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := newSearchTestChess(t, fen)
			key := chess.searchTTKey(keys)

			table := NewSearchTranspositionTable(14)
			table.Store(Node{
				key:   key,
				score: tt.entryScore,
				depth: 10,
				bound: tt.bound,
			})

			got, _ := chess.Negamax(3, 0, tt.alpha, tt.beta, nil, keys, table)
			if tt.wantCutoff {
				if got != tt.wantScore {
					t.Errorf("Negamax() = %d, want %d from TT cutoff", got, tt.wantScore)
				}
				return
			}

			want, _ := chess.Negamax(3, 0, tt.alpha, tt.beta, nil, keys, nil)
			if got != want {
				t.Errorf("Negamax() with non-cutting TT entry = %d, want %d", got, want)
			}
		})
	}
}

func TestChess_Search_TranspositionTable_Hits(t *testing.T) {
	keys := testKeys()
	chess := newSearchTestChess(t, "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1")

	tt := NewSearchTranspositionTable(16)
	chess.Search(3, nil, keys, tt)

	table := tt.(*SearchTranspositionTable)
	if table.hits == 0 {
		t.Errorf("Search() produced no TT hits (probes=%d, stores=%d)", table.probes, table.stores)
	}
	t.Logf("TT stats: probes=%d hits=%d stores=%d", table.probes, table.hits, table.stores)
}

func BenchmarkChess_Search_StartPosition(b *testing.B) {
	keys := testKeys()
	chess := NewChess()
	if err := chess.FEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"); err != nil {
		b.Fatalf("FEN() failed: %v", err)
	}

	for _, depth := range []int{3, 4, 5} {
		b.Run(fmt.Sprintf("no-tt/depth=%d", depth), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				chess.Search(depth, nil, keys, nil)
			}
		})
		b.Run(fmt.Sprintf("tt/depth=%d", depth), func(b *testing.B) {
			tt := NewSearchTranspositionTable(18)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				chess.Search(depth, nil, keys, tt)
			}
		})
	}
}
