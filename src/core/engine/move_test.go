package engine_test

import (
	"reflect"
	"testing"

	engine "serina/src/core/engine"
)

// sq converts an algebraic square (e.g. "e4") to the engine's bitboard index.
func sq(algebraic string) int {
	file := int(algebraic[0] - 'a')
	rank := int(algebraic[1] - '0')
	return 8*(rank-1) + (7 - file)
}

// pieceMove builds a move where the piece keeps the same board on the target square.
func pieceMove(board int, from, to string) engine.Move {
	return engine.Move{FromBoard: board, FromIndex: sq(from), ToBoard: board, ToIndex: sq(to)}
}

// promotionMove builds a White pawn promotion move.
func promotionMove(from, to string, toBoard int) engine.Move {
	return engine.Move{FromBoard: engine.WhitePawn, FromIndex: sq(from), ToBoard: toBoard, ToIndex: sq(to)}
}

func mustChess(t *testing.T, fen string) *engine.Chess {
	t.Helper()
	chess := engine.NewChess()
	if err := chess.FEN(fen); err != nil {
		t.Fatalf("cannot construct chess: invalid FEN (error = %v)", err)
	}
	return chess
}

// assertPosition compares every part of the position except the move counters.
// Halfmove and Fullmove are asserted separately by TestChess_MakeMove_MoveCounters.
func assertPosition(t *testing.T, got, want engine.Chess) {
	t.Helper()

	if got.Boards != want.Boards {
		for i := engine.WhitePawn; i <= engine.BlackKing; i++ {
			if got.Boards[i] != want.Boards[i] {
				t.Logf("board[%d] = %#x, want %#x", i, got.Boards[i], want.Boards[i])
			}
		}
		t.Errorf("position mismatch: boards differ")
	}

	if got.SideToMove != want.SideToMove {
		t.Errorf("side to move = %d, want %d", got.SideToMove, want.SideToMove)
	}

	if got.EnPassantTarget != want.EnPassantTarget {
		t.Errorf("en passant target = %d, want %d", got.EnPassantTarget, want.EnPassantTarget)
	}

	if got.CastlingPrivilege != want.CastlingPrivilege {
		t.Errorf("castling privilege = %d, want %d", got.CastlingPrivilege, want.CastlingPrivilege)
	}
}

func TestChess_Castling(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		cs      int
		wantFEN string
	}{
		{
			"WhiteKingSide_Success",
			"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			engine.WhiteKingSide,
			"r3k2r/8/8/8/8/8/8/R4RK1 b kq - 1 1",
		},
		{
			"WhiteQueenSide_Success",
			"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			engine.WhiteQueenSide,
			"r3k2r/8/8/8/8/8/8/2KR3R b kq - 1 1",
		},
		{
			"BlackKingSide_Success",
			"r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			engine.BlackKingSide,
			"r4rk1/8/8/8/8/8/8/R3K2R w KQ - 1 2",
		},
		{
			"BlackQueenSide_Success",
			"r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			engine.BlackQueenSide,
			"2kr3r/8/8/8/8/8/8/R3K2R w KQ - 1 2",
		},
		{
			"WhiteKingSide_ClearsEnPassant_Success",
			"r3k2r/8/8/3pP3/8/8/8/R3K2R w KQkq d6 0 12",
			engine.WhiteKingSide,
			"r3k2r/8/8/3pP3/8/8/8/R4RK1 b kq - 1 12",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := mustChess(t, tt.fen)
			want := mustChess(t, tt.wantFEN)

			chess.Castling(tt.cs)

			if !reflect.DeepEqual(*want, *chess) {
				t.Errorf("Castling() failed: got %+v, want %+v", *chess, *want)
			}
		})
	}
}

func TestChess_MakeMove(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		move    engine.Move
		wantFEN string
	}{
		{
			"QuietKnightMove_Success",
			"4k3/8/8/8/8/8/8/4K1N1 w - - 0 1",
			pieceMove(engine.WhiteKnight, "g1", "f3"),
			"4k3/8/8/8/8/5N2/8/4K3 b - - 1 1",
		},
		{
			"RookMoveLosesKingSideCastling_Success",
			"4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1",
			pieceMove(engine.WhiteRook, "h1", "h2"),
			"4k3/8/8/8/8/8/7R/R3K3 b Q - 1 1",
		},
		{
			"KingMoveLosesBothCastlingRights_Success",
			"4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1",
			pieceMove(engine.WhiteKing, "e1", "e2"),
			"4k3/8/8/8/8/8/4K3/R6R b - - 1 1",
		},
		{
			"BlackRookMoveLosesQueenSideCastling_Success",
			"r3k2r/8/8/8/8/8/8/4K3 b kq - 0 1",
			pieceMove(engine.BlackRook, "a8", "a7"),
			"4k2r/r7/8/8/8/8/8/4K3 w k - 1 2",
		},
		{
			"PawnDoublePushSetsEnPassant_Success",
			"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			pieceMove(engine.WhitePawn, "e2", "e4"),
			"4k3/8/8/8/4P3/8/8/4K3 b - e3 0 1",
		},
		{
			"BlackPawnDoublePushSetsEnPassant_Success",
			"4k3/4p3/8/8/8/8/8/4K3 b - - 0 1",
			pieceMove(engine.BlackPawn, "e7", "e5"),
			"4k3/8/8/4p3/8/8/8/4K3 w - e6 0 2",
		},
		{
			"SinglePawnPushClearsEnPassant_Success",
			"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1",
			pieceMove(engine.WhitePawn, "e5", "e6"),
			"4k3/8/4P3/3p4/8/8/8/4K3 b - - 0 1",
		},
		{
			"PawnCapture_Success",
			"4k3/8/8/3p4/4P3/8/8/4K3 w - - 0 1",
			pieceMove(engine.WhitePawn, "e4", "d5"),
			"4k3/8/8/3P4/8/8/8/4K3 b - - 0 1",
		},
		{
			"RookCapturesPawn_Success",
			"4k3/8/8/3p4/4R3/8/8/4K3 w - - 0 1",
			pieceMove(engine.WhiteRook, "e4", "d5"),
			"4k3/8/8/3R4/8/8/8/4K3 b - - 0 1",
		},
		{
			"EnPassantCapture_Success",
			"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1",
			pieceMove(engine.WhitePawn, "e5", "d6"),
			"4k3/8/3P4/8/8/8/8/4K3 b - - 0 1",
		},
		{
			"PromotionByPush_Success",
			"k7/4P3/8/8/8/8/8/4K3 w - - 0 1",
			promotionMove("e7", "e8", engine.WhiteQueen),
			"k3Q3/8/8/8/8/8/8/4K3 b - - 0 1",
		},
		{
			"PromotionByCapture_Success",
			"k6r/6P1/8/8/8/8/8/4K3 w - - 0 1",
			promotionMove("g7", "h8", engine.WhiteKnight),
			"k6N/8/8/8/8/8/8/4K3 b - - 0 1",
		},
		{
			"RookCaptureRemovesCastlingRight_Success",
			"r3k3/8/8/8/8/8/8/R3K2R w KQq - 0 1",
			pieceMove(engine.WhiteRook, "a1", "a8"),
			"R3k3/8/8/8/8/8/8/4K2R b K - 0 1",
		},
		{
			"CastlingDispatch_Success",
			"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			engine.Move{Castling: engine.WhiteKingSide},
			"r3k2r/8/8/8/8/8/8/R4RK1 b kq - 1 1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := mustChess(t, tt.fen)
			want := mustChess(t, tt.wantFEN)

			chess.MakeMove(tt.move)
			assertPosition(t, *chess, *want)
		})
	}
}

func TestChess_MakeMove_MoveCounters(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		move         engine.Move
		wantHalfmove int
		wantFullmove int
	}{
		{
			"WhiteQuietMove_Success",
			"4k3/8/8/8/8/8/8/4K1N1 w - - 0 1",
			pieceMove(engine.WhiteKnight, "g1", "f3"),
			1,
			1,
		},
		{
			"BlackQuietMove_Success",
			"4k3/8/8/8/8/5n2/8/K7 b - - 0 1",
			pieceMove(engine.BlackKnight, "f3", "g1"),
			1,
			2,
		},
		{
			"WhitePawnMoveResetsHalfmove_Success",
			"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			pieceMove(engine.WhitePawn, "e2", "e4"),
			0,
			1,
		},
		{
			"BlackPawnMoveResetsHalfmove_Success",
			"4k3/4p3/8/8/8/8/8/4K3 b - - 0 1",
			pieceMove(engine.BlackPawn, "e7", "e5"),
			0,
			2,
		},
		{
			"WhiteCaptureResetsHalfmove_Success",
			"4k3/8/8/3p4/4R3/8/8/4K3 w - - 0 1",
			pieceMove(engine.WhiteRook, "e4", "d5"),
			0,
			1,
		},
		{
			"BlackCaptureResetsHalfmove_Success",
			"4k3/8/8/8/3P4/4r3/8/K7 b - - 0 1",
			pieceMove(engine.BlackRook, "e3", "d4"),
			0,
			2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := mustChess(t, tt.fen)

			chess.MakeMove(tt.move)

			if chess.Halfmove != tt.wantHalfmove {
				t.Errorf("Halfmove = %d, want %d", chess.Halfmove, tt.wantHalfmove)
			}
			if chess.Fullmove != tt.wantFullmove {
				t.Errorf("Fullmove = %d, want %d", chess.Fullmove, tt.wantFullmove)
			}
		})
	}
}
