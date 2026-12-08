package engine

import (
	"reflect"
	"testing"
)

// move builds an expected move for a piece that keeps its board on promotion-less
// moves. Use promote for pawn promotions.
func move(board int, from, to string) Move {
	return Move{FromBoard: board, FromIndex: toIndex(from), ToBoard: board, ToIndex: toIndex(to)}
}

func promote(from, to string, toBoard int) Move {
	return Move{FromBoard: WhitePawn, FromIndex: toIndex(from), ToBoard: toBoard, ToIndex: toIndex(to)}
}

func TestChess_whites(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want uint64
	}{
		{
			"StartPosition_Success",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			0x000000000000FFFF, // White pieces on ranks 1 and 2
		},
		{
			"SparsePieces_Success",
			"4k3/8/8/8/4P3/8/8/4K3 w - - 0 1",
			0x0000000008000008, // E1 king and E4 pawn
		},
		{
			"NoWhitePieces_Success",
			"4k3/8/8/8/8/8/8/8 w - - 0 1",
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("whites() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.whites()
			if tt.want != got {
				t.Errorf("whites() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_blacks(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want uint64
	}{
		{
			"StartPosition_Success",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			0xFFFF000000000000, // Black pieces on ranks 7 and 8
		},
		{
			"SparsePieces_Success",
			"4k3/8/8/8/4p3/8/8/4K3 b - - 0 1",
			0x0800000008000000, // E8 king and E4 pawn
		},
		{
			"NoBlackPieces_Success",
			"8/8/8/8/8/8/8/4K3 w - - 0 1",
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("blacks() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}
			got := chess.blacks()
			if tt.want != got {
				t.Errorf("blacks() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_hAndVMove(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		fen   string
		index int
		want  uint64
	}{
		{
			"RookMiddle_WithKingsOnFile_Success",
			"4k3/8/8/8/4R3/8/8/4K3 w - - 0 1",
			toIndex("e4"),
			0x8080808F7080808, // Rank 4 plus E-file up to E8 and down to E1
		},
		{
			"RookCorner_KingBlocksRank_Success",
			"4k3/8/8/8/8/8/8/R3K3 w - - 0 1",
			toIndex("a1"),
			0x8080808080808078, // A-file plus B1..E1; E1 is the first blocker
		},
		{
			"RookBlockedByEnemyOnFile_Success",
			"4k3/4p3/8/8/4R3/8/8/4K3 w - - 0 1",
			toIndex("e4"),
			0x80808F7080808, // File stops at E7 and E1
		},
		{
			"RookTopRight_Success",
			"4k2R/8/8/8/8/8/8/4K3 w - - 0 1",
			toIndex("h8"),
			0xE01010101010101, // Rank 8 up to E8 blocker plus entire H-file
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("hAndVMove() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.hAndVMove(tt.index)
			if tt.want != got {
				t.Errorf("hAndVMove() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_dAndAntiD(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index int
		fen   string
		want  uint64
	}{
		{
			"BishopMiddle_Success",
			toIndex("e4"),
			"4k3/8/8/8/4B3/8/8/4K3 w - - 0 1",
			0x8041221400142241,
		},
		{
			"BishopBlockedByEnemyAntiDiagonal_Success",
			toIndex("e4"),
			"4k3/1b6/8/8/4B3/8/8/4K3 w - - 0 1",
			0x41221400142241,
		},
		{
			"BishopCornerA1_Success",
			toIndex("a1"),
			"4k3/8/8/8/8/8/8/B3K3 w - - 0 1",
			0x102040810204000,
		},
		{
			"BishopCornerH1_Success",
			toIndex("h1"),
			"4k3/8/8/8/8/8/8/4K2B w - - 0 1",
			0x8040201008040200,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("dAndAntiD() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.dAndAntiD(tt.index)
			if tt.want != got {
				t.Errorf("dAndAntiD() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_pawnEnPassantRules(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		fen  string
		side int
		want uint64
	}{
		{
			"WhiteTargetOnRank6_Success",
			"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1",
			White,
			0x100000000000, // D6
		},
		{
			"NoEnPassantTarget_Success",
			"4k3/8/8/3pP3/8/8/8/4K3 w - - 0 1",
			White,
			0,
		},
		{
			"WhiteTargetOnRank3_Success",
			"4k3/8/8/8/8/4pP2/8/4K3 w - e3 0 1",
			White,
			0,
		},
		{
			"UndefinedSide_Success",
			"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1",
			0,
			0,
		},
		{
			// A Black en passant target is on rank 3 (E3), not rank 5.
			"BlackTargetOnRank3_Defect",
			"4k3/8/8/8/8/4pP2/8/4K3 b - e3 0 1",
			Black,
			0x80000, // E3
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("pawnEnPassantRules() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.pawnEnPassantRules(tt.side)
			if tt.want != got {
				t.Errorf("pawnEnPassantRules() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_attackZone(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		fen  string
		side int
		mask uint64
		want uint64
	}{
		{
			"WhitePawnE2_AllSquares_Success",
			"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			White,
			^uint64(0),
			0x141C14, // Pawn attacks D3/F3 and king attacks D1/D2/F1/F2
		},
		{
			"WhitePawnE2_MaskD3_Success",
			"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			White,
			squares("d3"),
			0x100000, // D3 only
		},
		{
			"BlackPawnE7_AllSquares_Success",
			"4k3/4p3/8/8/8/8/8/4K3 w - - 0 1",
			Black,
			^uint64(0),
			0x141C140000000000, // Pawn attacks D6/F6 and king attacks adjacent squares
		},
		{
			"WhiteRook_MaskRestrictsRay_Success",
			"4k3/8/8/8/4R3/8/8/4K3 w - - 0 1",
			White,
			squares("e8", "a4", "e1", "h4", "h8"),
			0x800000081000008, // E8, A4, H4 and E1; H8 is not on a rook ray
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("attackZone() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.attackZone(tt.side, tt.mask)
			if tt.want != got {
				t.Errorf("attackZone() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_whiteKingDangerZone(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want uint64
	}{
		{
			"BlackRookE8_Success",
			"k3r3/8/8/8/8/8/8/4K3 w - - 0 1",
			0xF7C8080808080808, // E-file and rank 8, plus attacks from the A8 king
		},
		{
			"BlackPawnE7_Success",
			"k7/4p3/8/8/8/8/8/4K3 w - - 0 1",
			0x40C0140000000000, // D6/F6 plus attacks from the A8 king
		},
		{
			"WhitePawnBlocksRook_Success",
			"k3r3/8/8/8/4P3/8/8/4K3 w - - 0 1",
			0xF7C8080800000000, // Rook ray stops at the white E4 pawn
		},
		{
			"KingRemovedFromRay_Success",
			"k7/8/8/8/8/8/8/r3K3 w - - 0 1",
			0xC0C080808080807F, // The king is removed so rank 1 is not blocked at E1
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("whiteKingDangerZone() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.whiteKingDangerZone()
			if tt.want != got {
				t.Errorf("whiteKingDangerZone() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_whiteAttackZone(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want uint64
	}{
		{
			"WhitePawnE2_Success",
			"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			0x141414, // Pawn attacks D3/F3 and king attacks D1/D2/F1/F2
		},
		{
			"WhiteKnightG1_Success",
			"4k3/8/8/8/8/8/8/4K1N1 w - - 0 1",
			0x51C14, // Knight attacks E2/F3/H3 plus king attacks
		},
		{
			"EnPassantSquareIncluded_Success",
			"4k3/8/8/3p4/8/8/8/4K3 w - d6 0 1",
			0x100000001C14, // En passant target D6 is part of the attack zone
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("whiteAttackZone() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.whiteAttackZone()
			if tt.want != got {
				t.Errorf("whiteAttackZone() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_isBlackKingChecked(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want bool
	}{
		{
			"CheckedByRook_Success",
			"4k3/8/8/8/8/8/8/4R1K1 w - - 0 1",
			true,
		},
		{
			"CheckedByPawn_Success",
			"4k3/3P4/8/8/8/8/8/4K3 w - - 0 1",
			true,
		},
		{
			"CheckedByKnight_Success",
			"4k3/8/5N2/8/8/8/8/4K3 w - - 0 1",
			true,
		},
		{
			"RookBlockedByPawn_Success",
			"4k3/8/8/8/4p3/8/8/4R1K1 w - - 0 1",
			false,
		},
		{
			"NotChecked_Success",
			"4k3/8/8/8/8/8/8/K7 w - - 0 1",
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("isBlackKingChecked() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.isBlackKingChecked()
			if tt.want != got {
				t.Errorf("isBlackKingChecked() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_isWhiteKingChecked(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want bool
	}{
		{
			"CheckedByRook_Success",
			"4r1k1/8/8/8/8/8/8/4K3 b - - 0 1",
			true,
		},
		{
			"RookBlockedByPawn_Success",
			"4r1k1/8/8/8/4p3/8/8/4K3 b - - 0 1",
			false,
		},
		{
			"CheckedByKnight_Success",
			"6k1/8/8/8/8/5n2/8/4K3 b - - 0 1",
			true,
		},
		{
			"NotChecked_Success",
			"4k3/8/8/8/8/8/8/4K3 b - - 0 1",
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("isWhiteKingChecked() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.isWhiteKingChecked()
			if tt.want != got {
				t.Errorf("isWhiteKingChecked() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_calculateWhiteKingAttackers(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		fen   string
		want  uint64
		want2 bool
	}{
		{
			"NoAttackers_Success",
			"4k3/8/8/8/8/8/8/4K3 w - - 0 1",
			0,
			false,
		},
		{
			"RookAttacker_Success",
			"4k3/8/8/8/8/8/8/4K2r w - - 0 1",
			0x1, // H1 rook
			true,
		},
		{
			"KnightAttacker_Success",
			"4k3/8/8/8/8/5n2/8/4K3 w - - 0 1",
			0x40000, // F3 knight
			false,
		},
		{
			"PawnAttacker_Success",
			"4k3/8/8/8/8/8/3p4/4K3 w - - 0 1",
			0x1000, // D2 pawn
			false,
		},
		{
			"BishopAttacker_Success",
			"4k3/8/8/8/7b/8/8/4K3 w - - 0 1",
			0x1000000, // H4 bishop
			true,
		},
		{
			"QueenAttacker_Success",
			"4k3/8/8/8/8/8/8/1q2K3 w - - 0 1",
			0x40, // B1 queen
			true,
		},
		{
			"DoubleCheck_Success",
			"4k3/8/8/8/8/5n2/8/4K2r w - - 0 1",
			0x40001, // F3 knight and H1 rook
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("calculateWhiteKingAttackers() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got, got2 := chess.calculateWhiteKingAttackers()
			if tt.want != got {
				t.Errorf("calculateWhiteKingAttackers() attackers = %v, want %v", got, tt.want)
			}
			if tt.want2 != got2 {
				t.Errorf("calculateWhiteKingAttackers() sliding = %v, want %v", got2, tt.want2)
			}
		})
	}
}

func TestChess_whiteKingMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want []Move
	}{
		{
			"StartPositionBlocked_Success",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			nil,
		},
		{
			"OpenCenter_Success",
			"4k3/8/8/8/4K3/8/8/8 w - - 0 1",
			[]Move{
				move(WhiteKing, "e4", "f3"),
				move(WhiteKing, "e4", "e3"),
				move(WhiteKing, "e4", "d3"),
				move(WhiteKing, "e4", "f4"),
				move(WhiteKing, "e4", "d4"),
				move(WhiteKing, "e4", "f5"),
				move(WhiteKing, "e4", "e5"),
				move(WhiteKing, "e4", "d5"),
			},
		},
		{
			"Corner_Success",
			"7k/8/8/8/8/8/8/K7 w - - 0 1",
			[]Move{
				move(WhiteKing, "a1", "b1"),
				move(WhiteKing, "a1", "b2"),
				move(WhiteKing, "a1", "a2"),
			},
		},
		{
			"AvoidAttackedSquares_Success",
			"k3r3/8/8/8/8/8/8/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "f1"),
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "f2"),
				move(WhiteKing, "e1", "d2"),
			},
		},
		{
			"CaptureAttacker_Success",
			"k7/8/8/8/8/8/4r3/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "f1"),
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "e2"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("whiteKingMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.whiteKingMoves()
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("whiteKingMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_enPassantMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want []Move
	}{
		{
			"ValidCapture_Success",
			"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1",
			[]Move{
				move(WhitePawn, "e5", "d6"),
			},
		},
		{
			"TwoSourcePawns_Success",
			"4k3/8/8/2PpP3/8/8/8/4K3 w - d6 0 1",
			[]Move{
				move(WhitePawn, "e5", "d6"),
				move(WhitePawn, "c5", "d6"),
			},
		},
		{
			"IllegalBecauseOfSelfCheck_Success",
			"k7/8/8/4KPpr/8/8/8/8 w - g6 0 1",
			nil,
		},
		{
			"NoTarget_Success",
			"4k3/8/8/3pP3/8/8/8/4K3 w - - 0 1",
			nil,
		},
		{
			"TargetOnWrongRank_Success",
			"4k3/8/8/8/8/4pP2/8/4K3 w - e3 0 1",
			nil,
		},
		{
			"NoPawnBesideTarget_Success",
			"4k3/8/8/3p4/8/8/8/4K3 w - d6 0 1",
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("enPassantMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.enPassantMoves()
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("enPassantMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_pinSPMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		movePiece     int
		attackerIndex int
		pinPieceIndex int
		rayline       uint64
		want          []Move
	}{
		{
			"RookPinnedOnFile_Success",
			WhiteRook,
			toIndex("e8"),
			toIndex("e4"),
			squares("e2", "e3", "e4", "e5", "e6", "e7"),
			[]Move{
				move(WhiteRook, "e4", "e8"),
				move(WhiteRook, "e4", "e2"),
				move(WhiteRook, "e4", "e3"),
				move(WhiteRook, "e4", "e5"),
				move(WhiteRook, "e4", "e6"),
				move(WhiteRook, "e4", "e7"),
			},
		},
		{
			"BishopPinnedOnDiagonal_Success",
			WhiteBishop,
			toIndex("h7"),
			toIndex("f5"),
			squares("g6"),
			[]Move{
				move(WhiteBishop, "f5", "h7"),
				move(WhiteBishop, "f5", "g6"),
			},
		},
		{
			"QueenPinnedOnRank_Success",
			WhiteQueen,
			toIndex("a4"),
			toIndex("d4"),
			squares("b4", "c4", "d4", "e4", "f4", "g4"),
			[]Move{
				move(WhiteQueen, "d4", "a4"),
				move(WhiteQueen, "d4", "g4"),
				move(WhiteQueen, "d4", "f4"),
				move(WhiteQueen, "d4", "e4"),
				move(WhiteQueen, "d4", "c4"),
				move(WhiteQueen, "d4", "b4"),
			},
		},
		{
			"AdjacentAttacker_RaylineContainsOnlyPinSquare_Success",
			WhiteRook,
			toIndex("e5"),
			toIndex("e4"),
			squares("e4"),
			[]Move{
				move(WhiteRook, "e4", "e5"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pinSPMoves(tt.movePiece, tt.attackerIndex, tt.pinPieceIndex, tt.rayline)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("pinSPMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_pinPawnMovesInFile(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		pinPieceIndex int
		empty         uint64
		want          []Move
	}{
		{
			"PawnOnStartRank_DoublePush_Success",
			toIndex("e2"),
			^uint64(0),
			[]Move{
				move(WhitePawn, "e2", "e3"),
				move(WhitePawn, "e2", "e4"),
			},
		},
		{
			"DoublePushBlocked_Success",
			toIndex("e2"),
			squares("e3"),
			[]Move{
				move(WhitePawn, "e2", "e3"),
			},
		},
		{
			"PawnNotOnStartRank_SinglePush_Success",
			toIndex("e5"),
			^uint64(0),
			[]Move{
				move(WhitePawn, "e5", "e6"),
			},
		},
		{
			"AllSquaresBlocked_Success",
			toIndex("e2"),
			0,
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pinPawnMovesInFile(tt.pinPieceIndex, tt.empty)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("pinPawnMovesInFile() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_pinPawnMovesInDiagonal(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		direction     int
		pinPieceIndex int
		attackerIndex int
		want          []Move
	}{
		{
			"AdjacentAttackerOnDiagonal_Success",
			Diagonal,
			toIndex("e4"),
			toIndex("f5"),
			[]Move{
				move(WhitePawn, "e4", "f5"),
			},
		},
		{
			"AdjacentAttackerOnAntiDiagonal_Success",
			AntiDiagonal,
			toIndex("e4"),
			toIndex("d5"),
			[]Move{
				move(WhitePawn, "e4", "d5"),
			},
		},
		{
			"AttackerTooFarOnDiagonal_Success",
			Diagonal,
			toIndex("e4"),
			toIndex("h7"),
			nil,
		},
		{
			"AttackerTooFarOnAntiDiagonal_Success",
			AntiDiagonal,
			toIndex("e4"),
			toIndex("c6"),
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pinPawnMovesInDiagonal(tt.direction, tt.pinPieceIndex, tt.attackerIndex)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("pinPawnMovesInDiagonal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_appendPinMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		moves         []Move
		kingIndex     int
		attackerIndex int
		direction     int
		want          []Move
	}{
		{
			"RookPinnedOnFile_Success",
			"k3r3/8/8/8/4R3/8/8/4K3 w - - 0 1",
			nil,
			toIndex("e1"),
			toIndex("e8"),
			File,
			[]Move{
				move(WhiteRook, "e4", "e8"),
				move(WhiteRook, "e4", "e2"),
				move(WhiteRook, "e4", "e3"),
				move(WhiteRook, "e4", "e5"),
				move(WhiteRook, "e4", "e6"),
				move(WhiteRook, "e4", "e7"),
			},
		},
		{
			"BishopPinnedOnDiagonal_Success",
			"k7/8/8/8/7b/8/5B2/4K3 w - - 0 1",
			nil,
			toIndex("e1"),
			toIndex("h4"),
			Diagonal,
			[]Move{
				move(WhiteBishop, "f2", "h4"),
				move(WhiteBishop, "f2", "g3"),
			},
		},
		{
			"PawnPinnedOnFile_Success",
			"k3r3/8/8/8/8/4P3/8/4K3 w - - 0 1",
			nil,
			toIndex("e1"),
			toIndex("e8"),
			File,
			[]Move{
				move(WhitePawn, "e3", "e4"),
			},
		},
		{
			"PawnPinnedOnAntiDiagonal_Success",
			"k7/8/8/8/8/2b5/3P4/4K3 w - - 0 1",
			nil,
			toIndex("e1"),
			toIndex("c3"),
			AntiDiagonal,
			[]Move{
				move(WhitePawn, "d2", "c3"),
			},
		},
		{
			"PinnedKnightHasNoMove_Success",
			"k3r3/8/8/8/4N3/8/8/4K3 w - - 0 1",
			nil,
			toIndex("e1"),
			toIndex("e8"),
			File,
			nil,
		},
		{
			"NoPieceBetweenKingAndAttacker_Success",
			"k3r3/8/8/8/8/8/8/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "d1"),
			},
			toIndex("e1"),
			toIndex("e8"),
			File,
			[]Move{
				move(WhiteKing, "e1", "d1"),
			},
		},
		{
			"TwoWhitePiecesBetween_NoPin_Success",
			"k3r1R1/8/8/8/4B3/8/8/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "d1"),
			},
			toIndex("e1"),
			toIndex("e8"),
			File,
			[]Move{
				move(WhiteKing, "e1", "d1"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("appendPinMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			wp, wr, wn, wb, wq := chess.Boards[WhitePawn], chess.Boards[WhiteRook],
				chess.Boards[WhiteKnight], chess.Boards[WhiteBishop], chess.Boards[WhiteQueen]
			got := chess.appendPinMoves(tt.moves, tt.kingIndex, tt.attackerIndex, tt.direction, &wp, &wr, &wn, &wb, &wq)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("appendPinMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_appendPinMoves_RemovesPinnedKnight(t *testing.T) {
	chess := NewChess()
	if err := chess.FEN("k3r3/8/8/8/4N3/8/8/4K3 w - - 0 1"); err != nil {
		t.Fatalf("appendPinMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
	}

	wp, wr, wn, wb, wq := chess.Boards[WhitePawn], chess.Boards[WhiteRook],
		chess.Boards[WhiteKnight], chess.Boards[WhiteBishop], chess.Boards[WhiteQueen]
	if wn == 0 {
		t.Fatalf("test setup invalid: expected a white knight on E4")
	}

	chess.appendPinMoves(nil, toIndex("e1"), toIndex("e8"), File, &wp, &wr, &wn, &wb, &wq)

	if wn != 0 {
		t.Errorf("appendPinMoves() left pinned knight on temporary board = %v, want 0", wn)
	}
}

func TestChess_pinMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		kingIndex int
		want      []Move
	}{
		{
			"RookPinnedOnFile_Success",
			"k3r3/8/8/8/4R3/8/8/4K3 w - - 0 1",
			toIndex("e1"),
			[]Move{
				move(WhiteRook, "e4", "e8"),
				move(WhiteRook, "e4", "e2"),
				move(WhiteRook, "e4", "e3"),
				move(WhiteRook, "e4", "e5"),
				move(WhiteRook, "e4", "e6"),
				move(WhiteRook, "e4", "e7"),
			},
		},
		{
			"BishopPinnedOnDiagonal_Success",
			"k7/8/8/8/7b/8/5B2/4K3 w - - 0 1",
			toIndex("e1"),
			[]Move{
				move(WhiteBishop, "f2", "h4"),
				move(WhiteBishop, "f2", "g3"),
			},
		},
		{
			"PawnPinnedOnFile_Success",
			"k3r3/8/8/8/8/4P3/8/4K3 w - - 0 1",
			toIndex("e1"),
			[]Move{
				move(WhitePawn, "e3", "e4"),
			},
		},
		{
			"TwoPinsAtOnce_Success",
			"k3r3/8/8/8/7b/8/4RB2/4K3 w - - 0 1",
			toIndex("e1"),
			[]Move{
				move(WhiteRook, "e2", "e8"),
				move(WhiteRook, "e2", "e3"),
				move(WhiteRook, "e2", "e4"),
				move(WhiteRook, "e2", "e5"),
				move(WhiteRook, "e2", "e6"),
				move(WhiteRook, "e2", "e7"),
				move(WhiteBishop, "f2", "h4"),
				move(WhiteBishop, "f2", "g3"),
			},
		},
		{
			"NoPins_Success",
			"4k3/8/8/8/8/8/8/4K3 w - - 0 1",
			toIndex("e1"),
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("pinMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			wp, wr, wn, wb, wq := chess.Boards[WhitePawn], chess.Boards[WhiteRook],
				chess.Boards[WhiteKnight], chess.Boards[WhiteBishop], chess.Boards[WhiteQueen]
			got := chess.pinMoves(tt.kingIndex, &wp, &wr, &wn, &wb, &wq)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("pinMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_captureAttackerMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		attackerIndex int
		want          []Move
	}{
		{
			"PawnCapture_Success",
			"k7/8/8/8/5r2/4P3/8/4K3 w - - 0 1",
			toIndex("f4"),
			[]Move{
				move(WhitePawn, "e3", "f4"),
			},
		},
		{
			"RookCapture_Success",
			"k3r3/8/8/8/8/8/8/4R1K1 w - - 0 1",
			toIndex("e8"),
			[]Move{
				move(WhiteRook, "e1", "e8"),
			},
		},
		{
			"KnightCapture_Success",
			"k7/8/8/4r3/8/5N2/8/4K3 w - - 0 1",
			toIndex("e5"),
			[]Move{
				move(WhiteKnight, "f3", "e5"),
			},
		},
		{
			"BishopCapture_Success",
			"k7/8/5r2/8/8/2B5/8/4K3 w - - 0 1",
			toIndex("f6"),
			[]Move{
				move(WhiteBishop, "c3", "f6"),
			},
		},
		{
			"QueenCapture_Success",
			"k2r4/8/8/8/8/8/8/3QK3 w - - 0 1",
			toIndex("d8"),
			[]Move{
				move(WhiteQueen, "d1", "d8"),
			},
		},
		{
			"PawnCapturePromotion_Success",
			"k6r/6P1/8/8/8/8/8/4K3 w - - 0 1",
			toIndex("h8"),
			[]Move{
				promote("g7", "h8", WhiteQueen),
				promote("g7", "h8", WhiteRook),
				promote("g7", "h8", WhiteBishop),
				promote("g7", "h8", WhiteKnight),
			},
		},
		{
			"TwoSourcesCaptureSameAttacker_Success",
			"k7/8/8/4r3/6N1/5N2/8/4K3 w - - 0 1",
			toIndex("e5"),
			[]Move{
				move(WhiteKnight, "f3", "e5"),
				move(WhiteKnight, "g4", "e5"),
			},
		},
		{
			"NoCaptureAvailable_Success",
			"k3r3/8/8/8/8/8/8/4K3 w - - 0 1",
			toIndex("e8"),
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("captureAttackerMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			wp, wr, wn, wb, wq := chess.Boards[WhitePawn], chess.Boards[WhiteRook],
				chess.Boards[WhiteKnight], chess.Boards[WhiteBishop], chess.Boards[WhiteQueen]
			got := chess.captureAttackerMoves(wp, wr, wn, wb, wq, tt.attackerIndex)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("captureAttackerMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_appendBlockPawnMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		moves      []Move
		wp         uint64
		empty      uint64
		blockIndex int
		want       []Move
	}{
		{
			"PawnDirectlyBelowBlock_Success",
			[]Move{
				move(WhiteKing, "e1", "d1"),
			},
			squares("e3"),
			^uint64(0),
			toIndex("e4"),
			[]Move{
				move(WhiteKing, "e1", "d1"),
				move(WhitePawn, "e3", "e4"),
			},
		},
		{
			"DoublePushFromStartRank_Success",
			nil,
			squares("e2"),
			squares("e3"),
			toIndex("e4"),
			[]Move{
				move(WhitePawn, "e2", "e4"),
			},
		},
		{
			"PromotionOnLastRank_Success",
			nil,
			squares("e7"),
			^uint64(0),
			toIndex("e8"),
			[]Move{
				promote("e7", "e8", WhiteQueen),
				promote("e7", "e8", WhiteRook),
				promote("e7", "e8", WhiteBishop),
				promote("e7", "e8", WhiteKnight),
			},
		},
		{
			"PathBlocked_Success",
			nil,
			squares("e2"),
			0,
			toIndex("e4"),
			nil,
		},
		{
			"NoPawn_Success",
			nil,
			0,
			^uint64(0),
			toIndex("e4"),
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendBlockPawnMoves(tt.moves, tt.wp, tt.empty, tt.blockIndex)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("appendBlockPawnMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_appendBlockMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		moves      []Move
		blockIndex int
		want       []Move
	}{
		{
			"RookCanBlock_Success",
			"k7/8/8/8/8/8/8/4R1K1 w - - 0 1",
			nil,
			toIndex("e4"),
			[]Move{
				move(WhiteRook, "e1", "e4"),
			},
		},
		{
			"KnightCanBlock_Success",
			"k7/8/8/8/8/8/5N2/4K3 w - - 0 1",
			nil,
			toIndex("e4"),
			[]Move{
				move(WhiteKnight, "f2", "e4"),
			},
		},
		{
			"BishopCanBlock_Success",
			"k7/8/8/8/8/8/8/1B2K3 w - - 0 1",
			nil,
			toIndex("e4"),
			[]Move{
				move(WhiteBishop, "b1", "e4"),
			},
		},
		{
			"QueenCanBlock_Success",
			"k7/8/8/8/8/8/4Q3/4K3 w - - 0 1",
			nil,
			toIndex("e4"),
			[]Move{
				move(WhiteQueen, "e2", "e4"),
			},
		},
		{
			"MultiplePiecesCanBlock_Success",
			"k7/8/8/8/8/8/5N2/4R1K1 w - - 0 1",
			nil,
			toIndex("e4"),
			[]Move{
				move(WhiteRook, "e1", "e4"),
				move(WhiteKnight, "f2", "e4"),
			},
		},
		{
			"NoPieceCanBlock_Success",
			"k7/8/8/8/8/8/8/R5K1 w - - 0 1",
			nil,
			toIndex("e4"),
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("appendBlockMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			wr, wn, wb, wq := chess.Boards[WhiteRook], chess.Boards[WhiteKnight],
				chess.Boards[WhiteBishop], chess.Boards[WhiteQueen]
			got := chess.appendBlockMoves(tt.moves, wr, wn, wb, wq, tt.blockIndex)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("appendBlockMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_blockingAttackerMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		attackerIndex int
		kingIndex     int
		want          []Move
	}{
		{
			"RookCheckBlockedOnFile_Success",
			"k3r3/8/8/8/8/8/R7/4K3 w - - 0 1",
			toIndex("e8"),
			toIndex("e1"),
			[]Move{
				move(WhiteRook, "a2", "e2"),
			},
		},
		{
			"BishopCheckBlockedOnDiagonal_Success",
			"k7/8/8/8/7b/8/8/4K1R1 w - - 0 1",
			toIndex("h4"),
			toIndex("e1"),
			[]Move{
				move(WhiteRook, "g1", "g3"),
			},
		},
		{
			"RankCheckBlockedByPawnPush_Success",
			"k7/8/8/8/4K2r/5P2/8/8 w - - 0 1",
			toIndex("h4"),
			toIndex("e4"),
			[]Move{
				move(WhitePawn, "f3", "f4"),
			},
		},
		{
			"NoBlockingMove_Success",
			"k3r3/8/8/8/8/8/8/4K3 w - - 0 1",
			toIndex("e8"),
			toIndex("e1"),
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("blockingAttackerMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			wp, wr, wn, wb, wq := chess.Boards[WhitePawn], chess.Boards[WhiteRook],
				chess.Boards[WhiteKnight], chess.Boards[WhiteBishop], chess.Boards[WhiteQueen]
			got := chess.blockingAttackerMoves(wp, wr, wn, wb, wq, tt.attackerIndex, tt.kingIndex)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("blockingAttackerMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_pseudoLegalMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want []Move
	}{
		{
			"PawnPushAndCapture_Success",
			"k7/8/8/3p4/4P3/8/8/4K3 w - - 0 1",
			[]Move{
				move(WhitePawn, "e4", "e5"),
				move(WhitePawn, "e4", "d5"),
			},
		},
		{
			"DoublePush_Success",
			"k7/8/8/8/8/8/4P3/4K3 w - - 0 1",
			[]Move{
				move(WhitePawn, "e2", "e3"),
				move(WhitePawn, "e2", "e4"),
			},
		},
		{
			"Promotion_Success",
			"k7/4P3/8/8/8/8/8/7K w - - 0 1",
			[]Move{
				promote("e7", "e8", WhiteQueen),
				promote("e7", "e8", WhiteRook),
				promote("e7", "e8", WhiteBishop),
				promote("e7", "e8", WhiteKnight),
			},
		},
		{
			"AllPieceTypes_Success",
			"k7/8/8/8/8/8/8/R1BQK1N1 w - - 0 1",
			[]Move{
				move(WhiteRook, "a1", "b1"),
				move(WhiteRook, "a1", "a2"),
				move(WhiteRook, "a1", "a3"),
				move(WhiteRook, "a1", "a4"),
				move(WhiteRook, "a1", "a5"),
				move(WhiteRook, "a1", "a6"),
				move(WhiteRook, "a1", "a7"),
				move(WhiteRook, "a1", "a8"),
				move(WhiteKnight, "g1", "e2"),
				move(WhiteKnight, "g1", "h3"),
				move(WhiteKnight, "g1", "f3"),
				move(WhiteBishop, "c1", "d2"),
				move(WhiteBishop, "c1", "b2"),
				move(WhiteBishop, "c1", "e3"),
				move(WhiteBishop, "c1", "a3"),
				move(WhiteBishop, "c1", "f4"),
				move(WhiteBishop, "c1", "g5"),
				move(WhiteBishop, "c1", "h6"),
				move(WhiteQueen, "d1", "e2"),
				move(WhiteQueen, "d1", "d2"),
				move(WhiteQueen, "d1", "c2"),
				move(WhiteQueen, "d1", "f3"),
				move(WhiteQueen, "d1", "d3"),
				move(WhiteQueen, "d1", "b3"),
				move(WhiteQueen, "d1", "g4"),
				move(WhiteQueen, "d1", "d4"),
				move(WhiteQueen, "d1", "a4"),
				move(WhiteQueen, "d1", "h5"),
				move(WhiteQueen, "d1", "d5"),
				move(WhiteQueen, "d1", "d6"),
				move(WhiteQueen, "d1", "d7"),
				move(WhiteQueen, "d1", "d8"),
			},
		},
		{
			"NoPiecesToMove_Success",
			"k7/8/8/8/8/8/8/4K3 w - - 0 1",
			nil,
		},
		{
			"PawnBlocked_Success",
			"k7/8/8/4p3/4P3/8/8/4K3 w - - 0 1",
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("pseudoLegalMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			wp, wr, wn, wb, wq := chess.Boards[WhitePawn], chess.Boards[WhiteRook],
				chess.Boards[WhiteKnight], chess.Boards[WhiteBishop], chess.Boards[WhiteQueen]
			got := chess.pseudoLegalMoves(wp, wr, wn, wb, wq)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("pseudoLegalMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_pawnPseudoLegalMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		wp   uint64
		want []Move
	}{
		{
			"SingleAndDoublePush_Success",
			"k7/8/8/8/8/8/4P3/4K3 w - - 0 1",
			squares("e2"),
			[]Move{
				move(WhitePawn, "e2", "e3"),
				move(WhitePawn, "e2", "e4"),
			},
		},
		{
			"CapturesBothSides_Success",
			"k7/8/8/2p1p3/3P4/8/8/K7 w - - 0 1",
			squares("d4"),
			[]Move{
				move(WhitePawn, "d4", "d5"),
				move(WhitePawn, "d4", "e5"),
				move(WhitePawn, "d4", "c5"),
			},
		},
		{
			"EdgeFileCapture_Success",
			"k7/8/8/1p6/P7/8/8/K7 w - - 0 1",
			squares("a4"),
			[]Move{
				move(WhitePawn, "a4", "a5"),
				move(WhitePawn, "a4", "b5"),
			},
		},
		{
			"PromotionByPush_Success",
			"7k/1P6/8/8/8/8/8/K7 w - - 0 1",
			squares("b7"),
			[]Move{
				promote("b7", "b8", WhiteQueen),
				promote("b7", "b8", WhiteRook),
				promote("b7", "b8", WhiteBishop),
				promote("b7", "b8", WhiteKnight),
			},
		},
		{
			"BlockedAtE3_Success",
			"k7/8/8/8/8/4p3/4P3/4K3 w - - 0 1",
			squares("e2"),
			nil,
		},
		{
			"BlockedAtE4_Success",
			"k7/8/8/8/4p3/8/4P3/4K3 w - - 0 1",
			squares("e2"),
			[]Move{
				move(WhitePawn, "e2", "e3"),
			},
		},
		{
			"CapturePromotion_Success",
			"k5br/6P1/8/8/8/8/8/K7 w - - 0 1",
			squares("g7"),
			[]Move{
				promote("g7", "h8", WhiteQueen),
				promote("g7", "h8", WhiteRook),
				promote("g7", "h8", WhiteBishop),
				promote("g7", "h8", WhiteKnight),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("pawnPseudoLegalMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.pawnPseudoLegalMoves(tt.wp)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("pawnPseudoLegalMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_appendPieceMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		// Named input parameters for target function.
		moves   []Move
		kind    int
		pieces  uint64
		allowed uint64
		want    []Move
	}{
		{
			"Rook_Success",
			"4k3/8/8/8/4R3/8/8/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "d1"),
			},
			WhiteRook,
			squares("e4"),
			^squares("e1"),
			[]Move{
				move(WhiteKing, "e1", "d1"),
				move(WhiteRook, "e4", "e2"),
				move(WhiteRook, "e4", "e3"),
				move(WhiteRook, "e4", "h4"),
				move(WhiteRook, "e4", "g4"),
				move(WhiteRook, "e4", "f4"),
				move(WhiteRook, "e4", "d4"),
				move(WhiteRook, "e4", "c4"),
				move(WhiteRook, "e4", "b4"),
				move(WhiteRook, "e4", "a4"),
				move(WhiteRook, "e4", "e5"),
				move(WhiteRook, "e4", "e6"),
				move(WhiteRook, "e4", "e7"),
				move(WhiteRook, "e4", "e8"),
			},
		},
		{
			"Knight_Success",
			"4k3/8/8/8/8/8/8/4K1N1 w - - 0 1",
			nil,
			WhiteKnight,
			squares("g1"),
			^uint64(0),
			[]Move{
				move(WhiteKnight, "g1", "e2"),
				move(WhiteKnight, "g1", "h3"),
				move(WhiteKnight, "g1", "f3"),
			},
		},
		{
			"Bishop_Success",
			"4k3/8/8/8/8/8/8/2B1K3 w - - 0 1",
			nil,
			WhiteBishop,
			squares("c1"),
			^uint64(0),
			[]Move{
				move(WhiteBishop, "c1", "d2"),
				move(WhiteBishop, "c1", "b2"),
				move(WhiteBishop, "c1", "e3"),
				move(WhiteBishop, "c1", "a3"),
				move(WhiteBishop, "c1", "f4"),
				move(WhiteBishop, "c1", "g5"),
				move(WhiteBishop, "c1", "h6"),
			},
		},
		{
			"Queen_MaskRestrictsMoves_Success",
			"4k3/8/8/8/8/8/8/K2Q4 w - - 0 1",
			nil,
			WhiteQueen,
			squares("d1"),
			squares("d8", "h5", "a1", "h1", "d4"),
			[]Move{
				move(WhiteQueen, "d1", "h1"),
				move(WhiteQueen, "d1", "a1"),
				move(WhiteQueen, "d1", "d4"),
				move(WhiteQueen, "d1", "h5"),
				move(WhiteQueen, "d1", "d8"),
			},
		},
		{
			"MultiplePieces_Success",
			"4k3/8/8/8/8/8/8/R6R w - - 0 1",
			nil,
			WhiteRook,
			squares("a1", "h1"),
			squares("a8", "h8", "d1"),
			[]Move{
				move(WhiteRook, "h1", "d1"),
				move(WhiteRook, "h1", "h8"),
				move(WhiteRook, "a1", "d1"),
				move(WhiteRook, "a1", "a8"),
			},
		},
		{
			"NoPieces_Success",
			"4k3/8/8/8/8/8/8/4K3 w - - 0 1",
			nil,
			WhiteRook,
			0,
			^uint64(0),
			nil,
		},
		{
			"AllowedMaskEmpty_Success",
			"4k3/8/8/8/4R3/8/8/4K3 w - - 0 1",
			nil,
			WhiteRook,
			squares("e4"),
			0,
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("appendPieceMoves() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.appendPieceMoves(tt.moves, tt.kind, tt.pieces, tt.allowed)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("appendPieceMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_whiteMoveGeneration(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want []Move
	}{
		{
			"StartPosition_Success",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			[]Move{
				move(WhitePawn, "h2", "h3"),
				move(WhitePawn, "g2", "g3"),
				move(WhitePawn, "f2", "f3"),
				move(WhitePawn, "e2", "e3"),
				move(WhitePawn, "d2", "d3"),
				move(WhitePawn, "c2", "c3"),
				move(WhitePawn, "b2", "b3"),
				move(WhitePawn, "a2", "a3"),
				move(WhitePawn, "h2", "h4"),
				move(WhitePawn, "g2", "g4"),
				move(WhitePawn, "f2", "f4"),
				move(WhitePawn, "e2", "e4"),
				move(WhitePawn, "d2", "d4"),
				move(WhitePawn, "c2", "c4"),
				move(WhitePawn, "b2", "b4"),
				move(WhitePawn, "a2", "a4"),
				move(WhiteKnight, "g1", "h3"),
				move(WhiteKnight, "g1", "f3"),
				move(WhiteKnight, "b1", "c3"),
				move(WhiteKnight, "b1", "a3"),
			},
		},
		{
			"KingAndPawn_Success",
			"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "f1"),
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "f2"),
				move(WhiteKing, "e1", "d2"),
				move(WhitePawn, "e2", "e3"),
				move(WhitePawn, "e2", "e4"),
			},
		},
		{
			"EvadeRookCheck_Success",
			"k3r3/8/8/8/8/8/R7/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "f1"),
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "f2"),
				move(WhiteKing, "e1", "d2"),
				move(WhiteRook, "a2", "e2"),
			},
		},
		{
			"DoubleCheckOnlyKingMoves_Success",
			"k3r3/8/8/8/7b/8/8/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "f1"),
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "d2"),
			},
		},
		{
			"PinnedRookMovesAlongPin_Success",
			"k3r3/8/8/8/4R3/8/8/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "f1"),
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "f2"),
				move(WhiteKing, "e1", "e2"),
				move(WhiteKing, "e1", "d2"),
				move(WhiteRook, "e4", "e8"),
				move(WhiteRook, "e4", "e2"),
				move(WhiteRook, "e4", "e3"),
				move(WhiteRook, "e4", "e5"),
				move(WhiteRook, "e4", "e6"),
				move(WhiteRook, "e4", "e7"),
			},
		},
		{
			"BothCastlingMoves_Success",
			"4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1",
			[]Move{
				move(WhiteKing, "e1", "f1"),
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "f2"),
				move(WhiteKing, "e1", "e2"),
				move(WhiteKing, "e1", "d2"),
				move(WhiteRook, "h1", "g1"),
				move(WhiteRook, "h1", "f1"),
				move(WhiteRook, "h1", "h2"),
				move(WhiteRook, "h1", "h3"),
				move(WhiteRook, "h1", "h4"),
				move(WhiteRook, "h1", "h5"),
				move(WhiteRook, "h1", "h6"),
				move(WhiteRook, "h1", "h7"),
				move(WhiteRook, "h1", "h8"),
				move(WhiteRook, "a1", "d1"),
				move(WhiteRook, "a1", "c1"),
				move(WhiteRook, "a1", "b1"),
				move(WhiteRook, "a1", "a2"),
				move(WhiteRook, "a1", "a3"),
				move(WhiteRook, "a1", "a4"),
				move(WhiteRook, "a1", "a5"),
				move(WhiteRook, "a1", "a6"),
				move(WhiteRook, "a1", "a7"),
				move(WhiteRook, "a1", "a8"),
				{Castling: WhiteKingSide},
				{Castling: WhiteQueenSide},
			},
		},
		{
			"KingSideCastlingAttacked_Success",
			"4kr2/8/8/8/8/8/8/R3K2R w KQ - 0 1",
			[]Move{
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "e2"),
				move(WhiteKing, "e1", "d2"),
				move(WhiteRook, "h1", "g1"),
				move(WhiteRook, "h1", "f1"),
				move(WhiteRook, "h1", "h2"),
				move(WhiteRook, "h1", "h3"),
				move(WhiteRook, "h1", "h4"),
				move(WhiteRook, "h1", "h5"),
				move(WhiteRook, "h1", "h6"),
				move(WhiteRook, "h1", "h7"),
				move(WhiteRook, "h1", "h8"),
				move(WhiteRook, "a1", "d1"),
				move(WhiteRook, "a1", "c1"),
				move(WhiteRook, "a1", "b1"),
				move(WhiteRook, "a1", "a2"),
				move(WhiteRook, "a1", "a3"),
				move(WhiteRook, "a1", "a4"),
				move(WhiteRook, "a1", "a5"),
				move(WhiteRook, "a1", "a6"),
				move(WhiteRook, "a1", "a7"),
				move(WhiteRook, "a1", "a8"),
				{Castling: WhiteQueenSide},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("whiteMoveGeneration() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.whiteMoveGeneration()
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("whiteMoveGeneration() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_MoveGeneration(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		fen  string
		want []Move
	}{
		{
			"WhiteSideToMove_Success",
			"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			[]Move{
				move(WhiteKing, "e1", "f1"),
				move(WhiteKing, "e1", "d1"),
				move(WhiteKing, "e1", "f2"),
				move(WhiteKing, "e1", "d2"),
				move(WhitePawn, "e2", "e3"),
				move(WhitePawn, "e2", "e4"),
			},
		},
		{
			"BlackSideToMove_ReflectsMoves_Success",
			"4k3/4p3/8/8/8/8/8/4K3 b - - 0 1",
			[]Move{
				move(BlackKing, "e8", "f8"),
				move(BlackKing, "e8", "d8"),
				move(BlackKing, "e8", "f7"),
				move(BlackKing, "e8", "d7"),
				move(BlackPawn, "e7", "e6"),
				move(BlackPawn, "e7", "e5"),
			},
		},
		{
			"BlackStartPosition_Success",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR b KQkq - 0 1",
			[]Move{
				move(BlackPawn, "h7", "h6"),
				move(BlackPawn, "g7", "g6"),
				move(BlackPawn, "f7", "f6"),
				move(BlackPawn, "e7", "e6"),
				move(BlackPawn, "d7", "d6"),
				move(BlackPawn, "c7", "c6"),
				move(BlackPawn, "b7", "b6"),
				move(BlackPawn, "a7", "a6"),
				move(BlackPawn, "h7", "h5"),
				move(BlackPawn, "g7", "g5"),
				move(BlackPawn, "f7", "f5"),
				move(BlackPawn, "e7", "e5"),
				move(BlackPawn, "d7", "d5"),
				move(BlackPawn, "c7", "c5"),
				move(BlackPawn, "b7", "b5"),
				move(BlackPawn, "a7", "a5"),
				move(BlackKnight, "g8", "h6"),
				move(BlackKnight, "g8", "f6"),
				move(BlackKnight, "b8", "c6"),
				move(BlackKnight, "b8", "a6"),
			},
		},
		{
			"BlackCastling_Success",
			"r3k2r/8/8/8/8/8/8/4K3 b kq - 0 1",
			[]Move{
				move(BlackKing, "e8", "f8"),
				move(BlackKing, "e8", "d8"),
				move(BlackKing, "e8", "f7"),
				move(BlackKing, "e8", "e7"),
				move(BlackKing, "e8", "d7"),
				move(BlackRook, "h8", "g8"),
				move(BlackRook, "h8", "f8"),
				move(BlackRook, "h8", "h7"),
				move(BlackRook, "h8", "h6"),
				move(BlackRook, "h8", "h5"),
				move(BlackRook, "h8", "h4"),
				move(BlackRook, "h8", "h3"),
				move(BlackRook, "h8", "h2"),
				move(BlackRook, "h8", "h1"),
				move(BlackRook, "a8", "d8"),
				move(BlackRook, "a8", "c8"),
				move(BlackRook, "a8", "b8"),
				move(BlackRook, "a8", "a7"),
				move(BlackRook, "a8", "a6"),
				move(BlackRook, "a8", "a5"),
				move(BlackRook, "a8", "a4"),
				move(BlackRook, "a8", "a3"),
				move(BlackRook, "a8", "a2"),
				move(BlackRook, "a8", "a1"),
				{Castling: BlackKingSide},
				{Castling: BlackQueenSide},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("MoveGeneration() failed: cannot construct chess: invalid FEN (error = %v)", err)
			}

			got := chess.MoveGeneration()
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("MoveGeneration() = %v, want %v", got, tt.want)
			}
		})
	}
}
