package engine

import "testing"

func TestChess_pieceBoard(t *testing.T) {
	chess := NewChess()
	_ = chess.FEN("r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10")

	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		kind int
		side int
		want uint64
	}{
		{
			"pieceBoard_White_Success",
			WhitePawn,
			White,
			chess.Boards[WhitePawn],
		},
		{
			"pieceBoard_White_BlackSide_Success",
			WhitePawn,
			Black,
			chess.Boards[BlackPawn],
		},
		{
			"pieceBoard_WhiteKnight_WhiteSide_Success",
			WhiteKnight,
			White,
			chess.Boards[WhiteKnight],
		},
		{
			"pieceBoard_WhiteKnight_BlackSide_Success",
			WhiteKnight,
			Black,
			chess.Boards[BlackKnight],
		},
		{
			"pieceBoard_BlackKnight_BlackSide_Normalized_Success",
			BlackKnight,
			Black,
			chess.Boards[BlackKnight],
		},
		{
			"pieceBoard_WhiteQueen_BlackSide_Success",
			WhiteQueen,
			Black,
			chess.Boards[BlackQueen],
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := chess.pieceBoard(tt.kind, tt.side)
			if tt.want != got {
				t.Errorf("pieceBoard() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_rule(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		kind  int
		side  int
		index int
		want  uint64
	}{
		// Pawn attacks are directional: White attacks toward higher ranks,
		// Black toward lower ranks. File boundaries must not wrap around.
		{
			"WhitePawn_Central_Success",
			WhitePawn,
			White,
			toIndex("e4"),
			0x1400000000, // D5 and F5
		},
		{
			"BlackPawn_Central_Success",
			BlackPawn,
			Black,
			toIndex("e5"),
			0x14000000, // D4 and F4
		},
		{
			"WhitePawn_AFileBoundary_Success",
			WhitePawn,
			White,
			toIndex("a2"),
			0x400000, // B3 only
		},
		{
			"WhitePawn_HFileBoundary_Success",
			WhitePawn,
			White,
			toIndex("h2"),
			0x20000, // G3 only
		},
		{
			"WhitePawn_A7_AFileBoundary_Success",
			WhitePawn,
			White,
			toIndex("a7"),
			0x4000000000000000, // B8 only
		},
		{
			"WhitePawn_H7_HFileBoundary_Success",
			WhitePawn,
			White,
			toIndex("h7"),
			0x200000000000000, // G8 only
		},
		{
			"BlackPawn_A7_AFileBoundary_Success",
			BlackPawn,
			Black,
			toIndex("a7"),
			0x400000000000, // B6 only
		},
		{
			"BlackPawn_H7_HFileBoundary_Success",
			BlackPawn,
			Black,
			toIndex("h7"),
			0x20000000000, // G6 only
		},
		{
			"BlackPawn_A2_AFileBoundary_Success",
			BlackPawn,
			Black,
			toIndex("a2"),
			0x40, // B1 only
		},
		{
			"BlackPawn_H2_HFileBoundary_Success",
			BlackPawn,
			Black,
			toIndex("h2"),
			0x2, // G1 only
		},
		{
			"BlackPawn_SameSquareAsWhite_Success",
			BlackPawn,
			Black,
			toIndex("e4"),
			0x140000, // D3 and F3
		},

		// Sliding and jumping pieces are side-independent.
		{
			"WhiteRook_Corner_Success",
			WhiteRook,
			White,
			toIndex("a1"),
			0x808080808080807F, // Entire A-file and rank 1, except A1
		},
		{
			"BlackRook_Corner_Success",
			BlackRook,
			Black,
			toIndex("a8"),
			0x7F80808080808080, // Entire A-file and rank 8, except A8
		},
		{
			"WhiteKnight_Corner_Success",
			WhiteKnight,
			White,
			toIndex("g1"),
			0x50800, // E2, F3, H3
		},
		{
			"BlackKnight_Corner_Success",
			BlackKnight,
			Black,
			toIndex("a8"),
			0x20400000000000, // B6, C7
		},
		{
			"WhiteBishop_Corner_Success",
			WhiteBishop,
			White,
			toIndex("a1"),
			0x102040810204000, // A1-H8 diagonal, except A1
		},
		{
			"BlackBishop_Corner_Success",
			BlackBishop,
			Black,
			toIndex("h8"),
			0x2040810204080, // A1-H8 diagonal, except H8
		},
		{
			"WhiteQueen_Central_Success",
			WhiteQueen,
			White,
			toIndex("e4"),
			0x88492A1CF71C2A49, // Union of E4 rook and bishop rays
		},
		{
			"BlackQueen_Corner_Success",
			BlackQueen,
			Black,
			toIndex("a1"),
			0x8182848890A0C07F, // Union of A1 rook and bishop rays
		},
		{
			"WhiteKing_E1_Success",
			WhiteKing,
			White,
			toIndex("e1"),
			0x1C14, // D1, F1, D2, E2, F2
		},
		{
			"BlackKing_A8_Success",
			BlackKing,
			Black,
			toIndex("a8"),
			0x40C0000000000000, // A7, B7, B8
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			got := chess.rule(tt.kind, tt.side, tt.index)
			if tt.want != got {
				t.Errorf("rule() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_attacks(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		kind   int
		side   int
		pieces uint64
		mask   uint64
		want   uint64
	}{
		{
			"NoPieces_Success",
			WhitePawn,
			White,
			0,
			^uint64(0),
			0,
		},
		{
			"ZeroMask_Success",
			WhiteRook,
			White,
			squares("a1"),
			0,
			0,
		},
		{
			"WhitePawn_Single_Success",
			WhitePawn,
			White,
			squares("e4"),
			^uint64(0),
			0x1400000000, // D5 and F5
		},
		{
			"BlackPawn_Single_Success",
			BlackPawn,
			Black,
			squares("e5"),
			^uint64(0),
			0x14000000, // D4 and F4
		},
		{
			"WhitePawn_Multiple_Success",
			WhitePawn,
			White,
			squares("c4", "e4"),
			^uint64(0),
			0x5400000000, // B5, D5, F5
		},
		{
			"WhitePawn_MaskFilter_Success",
			WhitePawn,
			White,
			squares("c4", "e4"),
			squares("d5"),
			0x1000000000, // Both pawns attack D5
		},
		{
			"WhitePawn_MaskExcludesAll_Success",
			WhitePawn,
			White,
			squares("c4", "e4"),
			RankMasks[7],
			0,
		},
		{
			"BlackPawn_Multiple_Success",
			BlackPawn,
			Black,
			squares("c5", "e5"),
			^uint64(0),
			0x54000000, // B4, D4, F4
		},
		{
			"BlackPawn_MaskFilter_Success",
			BlackPawn,
			Black,
			squares("c5", "e5"),
			squares("d4"),
			0x10000000, // Both pawns attack D4
		},
		{
			"Knight_Single_Success",
			WhiteKnight,
			White,
			squares("g1"),
			^uint64(0),
			0x50800, // E2, F3, H3
		},
		{
			"Knight_Multiple_Success",
			WhiteKnight,
			White,
			squares("g1", "b1"),
			^uint64(0),
			0xA51800,
		},
		{
			"Knight_MaskFilter_Success",
			WhiteKnight,
			White,
			squares("g1", "b1"),
			squares("f3"),
			0x40000,
		},
		{
			"Knight_MaskExcludesAll_Success",
			WhiteKnight,
			White,
			squares("g1"),
			RankMasks[7],
			0,
		},
		{
			"Bishop_Single_Success",
			WhiteBishop,
			White,
			squares("a1"),
			^uint64(0),
			0x102040810204000, // A1-H8 diagonal, except A1
		},
		{
			"Queen_Single_Success",
			WhiteQueen,
			White,
			squares("e4"),
			^uint64(0),
			0x88492A1CF71C2A49, // Union of E4 rook and bishop rays
		},
		{
			"King_Single_Success",
			WhiteKing,
			White,
			squares("e1"),
			^uint64(0),
			0x1C14, // D1, F1, D2, E2, F2
		},
		{
			"King_MaskFilter_Success",
			WhiteKing,
			White,
			squares("e1"),
			squares("d1"),
			0x10,
		},
		{
			"BlackQueen_KindNormalized_Success",
			BlackQueen,
			Black,
			squares("a1"),
			^uint64(0),
			0x8182848890A0C07F, // Union of A1 rook and bishop rays
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			got := chess.attacks(tt.kind, tt.side, tt.pieces, tt.mask)
			if tt.want != got {
				t.Errorf("attacks() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChess_attackersTo(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		kind   int
		side   int
		pieces uint64
		target int
		want   uint64
	}{
		{
			"NoPieces_Success",
			WhitePawn,
			White,
			0,
			toIndex("d5"),
			0,
		},
		{
			"WhitePawn_TwoAttackers_Success",
			WhitePawn,
			White,
			squares("e4", "c4", "h2"),
			toIndex("d5"),
			0x28000000, // C4 and E4
		},
		{
			"WhitePawn_UnrelatedPieces_Failure",
			WhitePawn,
			White,
			squares("h2"),
			toIndex("d5"),
			0,
		},
		{
			"BlackPawn_TwoAttackers_Success",
			BlackPawn,
			Black,
			squares("e5", "c5", "h7"),
			toIndex("d4"),
			0x2800000000, // C5 and E5
		},
		{
			"BlackPawn_UnrelatedPieces_Failure",
			BlackPawn,
			Black,
			squares("h7"),
			toIndex("d4"),
			0,
		},
		{
			"WhitePawn_AFileBoundary_Success",
			WhitePawn,
			White,
			squares("b7", "h7"),
			toIndex("a8"),
			0x40000000000000, // B7 only; H7 wraps to the A-file
		},
		{
			"WhitePawn_HFileBoundary_Success",
			WhitePawn,
			White,
			squares("g7", "a7"),
			toIndex("h8"),
			0x2000000000000, // G7 only; A7 wraps to the H-file
		},
		{
			"BlackPawn_AFileBoundary_Success",
			BlackPawn,
			Black,
			squares("b2", "h2"),
			toIndex("a1"),
			0x4000, // B2 only; H2 wraps to the A-file
		},
		{
			"BlackPawn_HFileBoundary_Success",
			BlackPawn,
			Black,
			squares("g2", "a2"),
			toIndex("h1"),
			0x200, // G2 only; A2 wraps to the H-file
		},
		{
			"WhitePawn_NoRankOneAttacker_Failure",
			WhitePawn,
			White,
			squares("b2"),
			toIndex("a1"),
			0,
		},
		{
			"BlackPawn_NoRankEightAttacker_Failure",
			BlackPawn,
			Black,
			squares("b7"),
			toIndex("a8"),
			0,
		},
		{
			"Rook_Attackers_Success",
			WhiteRook,
			White,
			squares("a4", "h4", "g1"),
			toIndex("e4"),
			0x81000000, // A4 and H4
		},
		{
			"Bishop_Attackers_Success",
			WhiteBishop,
			White,
			squares("a1", "h8", "a8"),
			toIndex("d4"),
			0x0100000000000080, // A1 and H8
		},
		{
			"Knight_Attackers_Success",
			WhiteKnight,
			White,
			squares("e2", "h3", "f3", "d4"),
			toIndex("g1"),
			0x50800, // E2, F3 and H3
		},
		{
			"Queen_Attackers_Success",
			WhiteQueen,
			White,
			squares("a4", "e8", "d5", "f5", "a1"),
			toIndex("e4"),
			0x800001480000000, // A4, E8, D5 and F5; A1 is not on a queen ray
		},
		{
			"King_Attackers_Success",
			WhiteKing,
			White,
			squares("d1", "e2", "d2", "h1"),
			toIndex("e1"),
			0x1810, // D1, E2 and D2
		},
		{
			"BlackRook_KindNormalized_Success",
			BlackRook,
			Black,
			squares("a4", "h4", "g1"),
			toIndex("e4"),
			0x81000000, // A4 and H4
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := NewChess()
			got := chess.attackersTo(tt.kind, tt.side, tt.pieces, tt.target)
			if tt.want != got {
				t.Errorf("attackersTo() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_pawnAttackMask(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		side  int
		index int
		want  uint64
	}{
		{
			"WhitePawn_Central_Success",
			White,
			toIndex("e4"),
			0x1400000000, // D5 and F5
		},
		{
			"BlackPawn_Central_Success",
			Black,
			toIndex("e5"),
			0x14000000, // D4 and F4
		},
		{
			"BlackPawn_CentralSameSquare_Success",
			Black,
			toIndex("e4"),
			0x140000, // D3 and F3
		},
		{
			"WhitePawn_AFileBoundary_Success",
			White,
			toIndex("a2"),
			0x400000, // B3 only
		},
		{
			"WhitePawn_HFileBoundary_Success",
			White,
			toIndex("h2"),
			0x20000, // G3 only
		},
		{
			"WhitePawn_A7_AFileBoundary_Success",
			White,
			toIndex("a7"),
			0x4000000000000000, // B8 only
		},
		{
			"WhitePawn_H7_HFileBoundary_Success",
			White,
			toIndex("h7"),
			0x200000000000000, // G8 only
		},
		{
			"BlackPawn_A7_AFileBoundary_Success",
			Black,
			toIndex("a7"),
			0x400000000000, // B6 only
		},
		{
			"BlackPawn_H7_HFileBoundary_Success",
			Black,
			toIndex("h7"),
			0x20000000000, // G6 only
		},
		{
			"BlackPawn_A2_AFileBoundary_Success",
			Black,
			toIndex("a2"),
			0x40, // B1 only
		},
		{
			"BlackPawn_H2_HFileBoundary_Success",
			Black,
			toIndex("h2"),
			0x2, // G1 only
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pawnAttackMask(tt.side, tt.index)
			if tt.want != got {
				t.Errorf("pawnAttackMask() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_pawnAttacks(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		pieces uint64
		side   int
		want   uint64
	}{
		{
			"NoPawns_Success",
			0,
			White,
			0,
		},
		{
			"WhitePawn_Single_Central_Success",
			squares("e4"),
			White,
			0x1400000000, // D5 and F5
		},
		{
			"BlackPawn_Single_Central_Success",
			squares("e5"),
			Black,
			0x14000000, // D4 and F4
		},
		{
			"WhitePawns_A2AndH2_Success",
			squares("a2", "h2"),
			White,
			0x420000, // B3 and G3
		},
		{
			"WhitePawns_A7AndH7_Success",
			squares("a7", "h7"),
			White,
			0x4200000000000000, // B8 and G8
		},
		{
			"BlackPawns_A7AndH7_Success",
			squares("a7", "h7"),
			Black,
			0x420000000000, // B6 and G6
		},
		{
			"BlackPawns_A2AndH2_Success",
			squares("a2", "h2"),
			Black,
			0x42, // B1 and G1
		},
		{
			"WhitePawns_OverlappingAttacks_Success",
			squares("c4", "e4"),
			White,
			0x5400000000, // B5, D5 (shared) and F5
		},
		{
			"BlackPawns_OverlappingAttacks_Success",
			squares("c5", "e5"),
			Black,
			0x54000000, // B4, D4 (shared) and F4
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pawnAttacks(tt.pieces, tt.side)
			if tt.want != got {
				t.Errorf("pawnAttacks() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_pawnAttackersTo(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		pieces uint64
		side   int
		target int
		want   uint64
	}{
		{
			"NoPawns_Success",
			0,
			White,
			toIndex("d5"),
			0,
		},
		{
			"WhitePawn_TwoAttackers_Success",
			squares("e4", "c4", "h2"),
			White,
			toIndex("d5"),
			0x28000000, // C4 and E4
		},
		{
			"WhitePawn_UnrelatedPieces_Failure",
			squares("h2"),
			White,
			toIndex("d5"),
			0,
		},
		{
			"BlackPawn_TwoAttackers_Success",
			squares("e5", "c5", "h7"),
			Black,
			toIndex("d4"),
			0x2800000000, // C5 and E5
		},
		{
			"BlackPawn_UnrelatedPieces_Failure",
			squares("h7"),
			Black,
			toIndex("d4"),
			0,
		},
		{
			"WhitePawn_BothSidesOfTarget_Success",
			squares("a2", "c2", "h2"),
			White,
			toIndex("b3"),
			0xA000, // A2 and C2
		},
		{
			"BlackPawn_BothSidesOfTarget_Success",
			squares("a7", "c7", "h7"),
			Black,
			toIndex("b6"),
			0xA0000000000000, // A7 and C7
		},
		{
			"WhitePawn_AFileBoundary_Success",
			squares("b7", "h7"),
			White,
			toIndex("a8"),
			0x40000000000000, // B7 only; H7 wraps to the A-file
		},
		{
			"WhitePawn_HFileBoundary_Success",
			squares("g7", "a7"),
			White,
			toIndex("h8"),
			0x2000000000000, // G7 only; A7 wraps to the H-file
		},
		{
			"BlackPawn_AFileBoundary_Success",
			squares("b2", "h2"),
			Black,
			toIndex("a1"),
			0x4000, // B2 only; H2 wraps to the A-file
		},
		{
			"BlackPawn_HFileBoundary_Success",
			squares("g2", "a2"),
			Black,
			toIndex("h1"),
			0x200, // G2 only; A2 wraps to the H-file
		},
		{
			"WhitePawn_NoRankOneAttacker_Failure",
			squares("b2"),
			White,
			toIndex("a1"),
			0,
		},
		{
			"BlackPawn_NoRankEightAttacker_Failure",
			squares("b7"),
			Black,
			toIndex("a8"),
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pawnAttackersTo(tt.pieces, tt.side, tt.target)
			if tt.want != got {
				t.Errorf("pawnAttackersTo() = %v, want %v", got, tt.want)
			}
		})
	}
}

// squares converts algebraic squares into a bitboard so test inputs stay readable.
func squares(names ...string) uint64 {
	var bitboard uint64
	for _, name := range names {
		bitboard |= uint64(0x1) << uint64(toIndex(name))
	}
	return bitboard
}
