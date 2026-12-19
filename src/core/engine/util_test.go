package engine

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestIsValidIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index int
		want  bool
	}{
		{
			"IsValidIndex_Valid_Success",
			47,
			true,
		},
		{
			"IsValidIndex_Boundary_Lower_Success",
			0,
			true,
		},
		{
			"IsValidIndex_Boundary_Lower_Failure",
			-1,
			false,
		},
		{
			"IsValidIndex_Boundary_Upper_Success",
			63,
			true,
		},
		{
			"IsValidIndex_Boundary_Upper_Failure",
			64,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidIndex(tt.index)
			if got != tt.want {
				t.Errorf("isValidIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClearBit(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index    int
		bitboard *uint64
	}{
		{
			"ClearBit_Success",
			34,
			new(uint64(rand.Int63n(math.MaxInt64))),
		},
		{
			"ClearBit_Boundary_Lower_Success",
			0,
			new(uint64(rand.Int63n(math.MaxInt64))),
		},
		{
			"ClearBit_Boundary_Upper_Success",
			63,
			new(uint64(rand.Int63n(math.MaxInt64))),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Get the old value of bitboard before clearing bit
			oldbb := *tt.bitboard

			clearBit(tt.index, tt.bitboard)

			mask := uint64(0x1) << uint64(tt.index)

			// Business rule check: clear bit should make the bit at that specific index
			// to 0
			if *tt.bitboard&mask != 0 {
				t.Errorf("clearBit() failed: the bit at index %d is not 0", tt.index)
			}

			// Business rule: clear bit must affect the bit at 'index', other bits should
			// preserver their value -> newbb OR mask = oldbb OR mask (mask = 1 << index)
			if *tt.bitboard|mask != oldbb|mask {
				t.Error("clearBit() failed: other bits aside from index was modified")
			}
		})
	}
}

func TestSetBit(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index    int
		bitboard *uint64
	}{
		{
			"SetBit_Success",
			34,
			new(uint64(rand.Int63n(math.MaxInt64))),
		},
		{
			"SetBit_Boundary_Lower_Success",
			0,
			new(uint64(rand.Int63n(math.MaxInt64))),
		},
		{
			"SetBit_Boundary_Upper_Success",
			63,
			new(uint64(rand.Int63n(math.MaxInt64))),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldbb := *tt.bitboard
			setBit(tt.index, tt.bitboard)

			mask := uint64(0x1) << uint64(tt.index)

			// Business rule check: set bit should make the bit at that specific index
			// to 0
			if *tt.bitboard&mask != mask {
				t.Errorf("setBit() failed: the bit at index %d is not 1", tt.index)
			}

			// Business rule: set bit must affect the bit at 'index', other bits should
			// preserver their value -> newbb OR mask = oldbb OR mask (mask = 1 << index)
			if *tt.bitboard|mask != oldbb|mask {
				t.Error("setBit() failed: other bits aside from index was modified")
			}
		})
	}
}

func TestHyperbolaQuintessence(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		o    uint64
		r    uint64
		mask uint64
		want uint64
	}{
		// Bitboard convention: index 0 is H1, index 63 is A8.
		// o is the occupancy bitboard and must include the piece bitboard r.
		// mask is the full rank/file/diagonal/anti-diagonal line mask.

		// Rank (horizontal) cases.
		{
			"Rank_Empty_PieceH1",
			0x1, 0x1, 0xFF, 0xFE,
		},
		{
			"Rank_Empty_PieceD1",
			0x10, 0x10, 0xFF, 0xEF,
		},
		{
			"Rank_Empty_PieceA1",
			0x80, 0x80, 0xFF, 0x7F,
		},
		{
			"Rank_BlockersBothSides_D1",
			0x54, 0x10, 0xFF, 0x6C,
		},
		{
			"Rank_AdjacentBlockers_D1",
			0x38, 0x10, 0xFF, 0x28,
		},
		{
			"Rank_BlockersBothSides_D4",
			0x52000000, 0x10000000, 0xFF000000, 0x6E000000,
		},
		{
			"Rank_FullOccupancy_D1",
			0xFF, 0x10, 0xFF, 0x28,
		},

		// File (vertical) cases.
		{
			"File_Empty_PieceD4",
			0x10000000, 0x10000000, 0x1010101010101010, 0x1010101000101010,
		},
		{
			"File_BlockersBothSides_D4",
			0x10000010001000, 0x10000000, 0x1010101010101010, 0x10101000101000,
		},
		{
			"File_BlockerAbove_A1",
			0x80000080, 0x80, 0x8080808080808080, 0x80808000,
		},
		{
			"File_FullOccupancy_D4",
			0x1010101010101010, 0x10000000, 0x1010101010101010, 0x1000100000,
		},

		// Diagonal cases (A1-H8 is the main diagonal used here).
		{
			"Diagonal_Empty_PieceD4",
			0x10000000, 0x10000000, 0x102040810204080, 0x102040800204080,
		},
		{
			"Diagonal_BlockersBothSides_D4",
			0x40010004000, 0x10000000, 0x102040810204080, 0x40800204000,
		},
		{
			"Diagonal_Empty_PieceA1",
			0x80, 0x80, 0x102040810204080, 0x102040810204000,
		},
		{
			"Diagonal_Empty_PieceH8",
			0x100000000000000, 0x100000000000000, 0x102040810204080, 0x2040810204080,
		},
		{
			"Diagonal_SingleSquare_A8",
			0x8000000000000000, 0x8000000000000000, 0x8000000000000000, 0x0,
		},

		// Anti-diagonal cases.
		{
			"AntiDiagonal_Empty_PieceD4",
			0x10000000, 0x10000000, 0x80402010080402, 0x80402000080402,
		},
		{
			"AntiDiagonal_BlockersBothSides_D4",
			0x400010000400, 0x10000000, 0x80402010080402, 0x402000080400,
		},
		{
			"AntiDiagonal_Empty_PieceH1",
			0x1, 0x1, 0x8040201008040201, 0x8040201008040200,
		},
		{
			"AntiDiagonal_SingleSquare_A1",
			0x80, 0x80, 0x80, 0x0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hyperbolaQuintessence(tt.o, tt.r, tt.mask)
			if got != tt.want {
				t.Logf("Expected bitboard: \n%s", getBitboardRepresentation(tt.want))
				t.Logf("Expected bitboard: \n%s", getBitboardRepresentation(got))
				t.Errorf("hyperbolaQuintessence() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		algebraic string
		want      int
	}{
		{
			"ToIndex_Success",
			"a5",
			39,
		},
		{
			"ToIndex_Boundary_Lower_Success",
			"H1",
			0,
		},
		{
			"ToIndex_Boundary_Upper_Success",
			"a8",
			63,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toIndex(tt.algebraic)
			if got != tt.want {
				t.Errorf("toIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToAlgebraic(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index int
		want  string
	}{
		{
			"ToAlgebraic_Success",
			39,
			"a5",
		},
		{
			"ToAlgebraic_Boundary_Lower_Success",
			0,
			"h1",
		},
		{
			"ToAlgebraic_Boundary_Upper_Success",
			63,
			"a8",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toAlgebraic(tt.index)
			if got != tt.want {
				t.Errorf("toAlgebraic() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsPieceAtIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		bitboard uint64
		index    int
		want     bool
	}{
		{
			"IsPieceAtIndex_Single_Piece_Success",
			uint64(64),
			6,
			true,
		},
		{
			"IsPieceAtIndex_Multiple_Pieces_Success",
			uint64(16 + 128 + 1024 + 4),
			4,
			true,
		},
		{
			"IsPieceAtIndex_Boundary_Lower_Success",
			uint64(1),
			0,
			true,
		},
		{
			"IsPieceAtIndex_Boundary_Upper_Success",
			uint64(1 << 63),
			63,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isPieceAtIndex(tt.bitboard, tt.index)
			if got != tt.want {
				t.Errorf("isPieceAtIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetRankIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index int
		want  int
	}{
		{
			"TestGetRankIndex_Success",
			37,
			4,
		},
		{
			"TestGetRankIndex_Boundary_Lower_Success",
			0,
			0,
		},
		{
			"TestGetRankIndex_Boundary_Upper_Success",
			63,
			7,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getRankIndex(tt.index)
			if got != tt.want {
				t.Errorf("getRankIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetFileIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index int
		want  int
	}{
		{
			"TestGetFileIndex_Success",
			37,
			2,
		},
		{
			"TestGetFileIndex_Boundary_Lower_Success",
			0,
			7,
		},
		{
			"TestGetFileIndex_Boundary_Upper_Success",
			63,
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getFileIndex(tt.index)
			if got != tt.want {
				t.Errorf("getFileIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetDiagonalIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index int
		want  int
	}{
		{
			"TestGetDiagonalIndex_Success",
			37,
			5,
		},
		{
			"TestGetDiagonalIndex_Boundary_Lower_Success",
			0,
			14,
		},
		{
			"TestGetDiagnonalIndex_Boundary_Upper_Success",
			63,
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDiagonalIndex(tt.index)
			if got != tt.want {
				t.Errorf("getDiagonalIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetAntiDiagonalIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index int
		want  int
	}{
		{
			"TestGetAntiDiagonallIndex_Success",
			37,
			8,
		},
		{
			"TestGetAntiDiagonalIndex_Boundary_Lower_Success",
			0,
			7,
		},
		{
			"TestGetAntiDiagonalIndex_Boundary_Upper_Success",
			63,
			7,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getAntiDiagonalIndex(tt.index)
			if got != tt.want {
				t.Errorf("getAntiDiagonalIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFlipBoardThroughHorizontalAxis(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		bitboard uint64
		want     uint64
	}{
		// Flipping through the horizontal axis mirrors ranks: rank 1 <-> rank 8,
		// rank 2 <-> rank 7, rank 3 <-> rank 6, rank 4 <-> rank 5.
		// Files must stay unchanged.
		{
			"FlipBoard_Empty_Success",
			0x0000000000000000, 0x0000000000000000,
		},
		{
			"FlipBoard_SinglePiece_H1_Success",
			0x0000000000000001, 0x0100000000000000,
		},
		{
			"FlipBoard_SinglePiece_A1_Success",
			0x0000000000000080, 0x8000000000000000,
		},
		{
			"FlipBoard_SinglePiece_H8_Success",
			0x0100000000000000, 0x0000000000000001,
		},
		{
			"FlipBoard_SinglePiece_A8_Success",
			0x8000000000000000, 0x0000000000000080,
		},
		{
			"FlipBoard_SinglePiece_E4_Success",
			0x0000000008000000, 0x0000000800000000,
		},
		{
			"FlipBoard_SinglePiece_E5_Success",
			0x0000000800000000, 0x0000000008000000,
		},
		{
			"FlipBoard_SinglePiece_D1Queen_Success",
			0x0000000000000010, 0x1000000000000000,
		},
		{
			"FlipBoard_SinglePiece_B1Knight_Success",
			0x0000000000000040, 0x4000000000000000,
		},
		{
			"FlipBoard_Rank1_Success",
			0x00000000000000FF, 0xFF00000000000000,
		},
		{
			"FlipBoard_Rank2_Success",
			0x000000000000FF00, 0x00FF000000000000,
		},
		{
			"FlipBoard_Rank4_Success",
			0x00000000FF000000, 0x000000FF00000000,
		},
		{
			"FlipBoard_Rank5_Success",
			0x000000FF00000000, 0x00000000FF000000,
		},
		{
			"FlipBoard_Rank7_Success",
			0x00FF000000000000, 0x000000000000FF00,
		},
		{
			"FlipBoard_Rank8_Success",
			0xFF00000000000000, 0x00000000000000FF,
		},
		{
			"FlipBoard_WhiteStartingArmy_Success",
			0x000000000000FFFF, 0xFFFF000000000000,
		},
		{
			"FlipBoard_BlackStartingArmy_Success",
			0xFFFF000000000000, 0x000000000000FFFF,
		},
		{
			"FlipBoard_MixedPosition_Success",
			0x0000000008001088, 0x8810000800000000,
		},
		{
			"FlipBoard_FullBoard_Success",
			0xFFFFFFFFFFFFFFFF, 0xFFFFFFFFFFFFFFFF,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flipBoardThroughHorizontalAxis(tt.bitboard)
			if got != tt.want {
				t.Errorf("flipBoardThroughHorizontalAxis() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFlipIndexThroughHorizontalAxis(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index int
		want  int
	}{
		// The file part (index % 8) must be preserved while the rank part
		// (index / 8) is mirrored: 0 <-> 7, 1 <-> 6, 2 <-> 5, 3 <-> 4.
		{
			"FlipIndex_Success",
			37, 29,
		},
		{
			"FlipIndex_Boundary_Lower_Success",
			0, 56,
		},
		{
			"FlipIndex_Boundary_Upper_Success",
			63, 7,
		},
		{
			"FlipIndex_H1_Success",
			0, 56,
		},
		{
			"FlipIndex_A1_Success",
			7, 63,
		},
		{
			"FlipIndex_H2_Success",
			8, 48,
		},
		{
			"FlipIndex_E4_Success",
			27, 35,
		},
		{
			"FlipIndex_E5_Success",
			35, 27,
		},
		{
			"FlipIndex_A4_Success",
			31, 39,
		},
		{
			"FlipIndex_H5_Success",
			32, 24,
		},
		{
			"FlipIndex_A7_Success",
			55, 15,
		},
		{
			"FlipIndex_H8_Success",
			56, 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flipIndexThroughHorizontalAxis(tt.index)
			if got != tt.want {
				t.Errorf("flipIndexThroughHorizontalAxis() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_clearBitAcrossBoards(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index     int
		bitboards []*uint64
	}{
		{
			"ClearBitAcrossBoards_MultipleBoards_Success",
			34,
			[]*uint64{
				new(uint64(0x0000000400000001)), // bit 0 and bit 34
				new(uint64(0x0000000100000000)), // bit 32 only
				new(uint64(0x0000001400000000)), // bit 34 and bit 36
			},
		},
		{
			"ClearBitAcrossBoards_Boundary_Lower_Success",
			0,
			[]*uint64{
				new(uint64(0x0000000000000001)), // bit 0 only
				new(uint64(0x0000000400000001)), // bit 0 and bit 34
				new(uint64(0x0000000400000000)), // bit 34 only
			},
		},
		{
			"ClearBitAcrossBoards_Boundary_Upper_Success",
			63,
			[]*uint64{
				new(uint64(0x8000000000000000)), // bit 63 only
				new(uint64(0x8000000000000001)), // bit 63 and bit 0
				new(uint64(0x0000000000000001)), // bit 0 only
			},
		},
		{
			"ClearBitAcrossBoards_BitAlreadyZero_Success",
			34,
			[]*uint64{
				new(uint64(0x0000000000000001)), // bit 0 only
				new(uint64(0x8000000000000000)), // bit 63 only
			},
		},
		{
			"ClearBitAcrossBoards_NoBoards_Success",
			34,
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var oldBitboards []uint64
			for _, bb := range tt.bitboards {
				oldbb := *bb
				oldBitboards = append(oldBitboards, oldbb)
			}

			clearBitAcrossBoards(tt.index, tt.bitboards...)

			mask := uint64(0x1) << uint64(tt.index)

			// Business rule check: clear bit should make the bit at that specific index
			// to 0
			for i, bitboard := range tt.bitboards {
				if *bitboard&mask != 0 {
					t.Errorf("clearBitAcrossBoards() failed: the bit at index %d is not 0", tt.index)
				}

				// Business rule: clear bit must affect the bit at 'index', other bits should
				// preserver their value -> newbb OR mask = oldbb OR mask (mask = 1 << index)
				if *bitboard|mask != oldBitboards[i]|mask {
					t.Error("clearBitAcrossBoards() failed: other bits aside from index was modified")
				}

			}
		})
	}
}

func Test_isAtSameRank(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index1 int
		index2 int
		want   bool
	}{
		{
			"SameRank_Rank1Boundary_Success",
			toIndex("h1"),
			toIndex("a1"),
			true,
		},
		{
			"SameRank_Middle_Success",
			toIndex("e4"),
			toIndex("h4"),
			true,
		},
		{
			"SameRank_DifferentRank_Failure",
			toIndex("e4"),
			toIndex("e5"),
			false,
		},
		{
			"SameRank_AdjacentRanksBoundary_Failure",
			toIndex("a1"),
			toIndex("h2"),
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAtSameRank(tt.index1, tt.index2)
			if tt.want != got {
				t.Errorf("isAtSameRank() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_isAtSameFile(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index1 int
		index2 int
		want   bool
	}{
		{
			"SameFile_AFileBoundary_Success",
			toIndex("a1"),
			toIndex("a8"),
			true,
		},
		{
			"SameFile_Middle_Success",
			toIndex("e4"),
			toIndex("e5"),
			true,
		},
		{
			"SameFile_HFileBoundary_Success",
			toIndex("h1"),
			toIndex("h8"),
			true,
		},
		{
			"SameFile_AdjacentFilesBoundary_Failure",
			toIndex("e4"),
			toIndex("d4"),
			false,
		},
		{
			"SameFile_OppositeFiles_Failure",
			toIndex("a1"),
			toIndex("h1"),
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAtSameFile(tt.index1, tt.index2)
			if tt.want != got {
				t.Errorf("isAtSameFile() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_isAtSameDiagonal(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index1 int
		index2 int
		want   bool
	}{
		{
			"SameDiagonal_MainDiagonalBoundary_Success",
			toIndex("a1"),
			toIndex("h8"),
			true,
		},
		{
			"SameDiagonal_Middle_Success",
			toIndex("d4"),
			toIndex("h8"),
			true,
		},
		{
			"SameDiagonal_AdjacentDiagonalsBoundary_Failure",
			toIndex("e4"),
			toIndex("d4"),
			false,
		},
		{
			"SameDiagonal_OppositeCorners_Failure",
			toIndex("h1"),
			toIndex("a8"),
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAtSameDiagonal(tt.index1, tt.index2)
			if tt.want != got {
				t.Errorf("isAtSameDiagonal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_isAtSameAntiDiagonal(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index1 int
		index2 int
		want   bool
	}{
		{
			"SameAntiDiagonal_MainAntiDiagonalBoundary_Success",
			toIndex("h1"),
			toIndex("a8"),
			true,
		},
		{
			"SameAntiDiagonal_Middle_Success",
			toIndex("d4"),
			toIndex("c5"),
			true,
		},
		{
			"SameAntiDiagonal_AdjacentAntiDiagonalsBoundary_Failure",
			toIndex("e4"),
			toIndex("d4"),
			false,
		},
		{
			"SameAntiDiagonal_OppositeCorners_Failure",
			toIndex("a1"),
			toIndex("h8"),
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAtSameAntiDiagonal(tt.index1, tt.index2)
			if tt.want != got {
				t.Errorf("isAtSameAntiDiagonal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_calculateRayAttackLine(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		min       int
		max       int
		direction int
		want      uint64
	}{
		// Both endpoints are excluded: only the squares strictly between min and
		// max on the line selected by direction are returned.
		{
			"Rank_AdjacentSquares_Empty",
			toIndex("h1"),
			toIndex("e1"),
			Rank,
			0x6, // F1, G1
		},
		{
			"Rank_FullRank_Empty",
			toIndex("h1"),
			toIndex("a1"),
			Rank,
			0x7E, // B1..G1
		},
		{
			"Rank_MiddleOfBoard_Empty",
			toIndex("h4"),
			toIndex("d4"),
			Rank,
			0x0E000000, // E4, F4, G4
		},
		{
			"Rank_NoSquaresBetween_Empty",
			toIndex("e1"),
			toIndex("d1"),
			Rank,
			0x0,
		},
		{
			"File_AdjacentSquares_Empty",
			toIndex("e4"),
			toIndex("e5"),
			File,
			0x0,
		},
		{
			"File_MiddleOfBoard_Empty",
			toIndex("e1"),
			toIndex("e4"),
			File,
			0x80800, // E2, E3
		},
		{
			"Diagonal_MiddleOfBoard_Empty",
			toIndex("d4"),
			toIndex("g7"),
			Diagonal,
			0x40800000000, // E5, F6
		},
		{
			"Diagonal_AdjacentSquares_Empty",
			toIndex("a1"),
			toIndex("b2"),
			Diagonal,
			0x0,
		},
		{
			"AntiDiagonal_MiddleOfBoard_Empty",
			toIndex("g1"),
			toIndex("d4"),
			AntiDiagonal,
			0x80400, // E3, F2
		},
		{
			"AntiDiagonal_AdjacentSquares_Empty",
			toIndex("e4"),
			toIndex("d5"),
			AntiDiagonal,
			0x0,
		},
		{
			"SameSquare_Empty",
			toIndex("e4"),
			toIndex("e4"),
			Rank,
			0x0,
		},
		{
			"UnknownDirection_Empty",
			toIndex("e1"),
			toIndex("e4"),
			0, // Not a defined direction
			0x0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateRayAttackLine(tt.min, tt.max, tt.direction)
			if tt.want != got {
				t.Errorf("calculateRayAttackLine() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_appendDestinationMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		moves        []Move
		fromBoard    int
		toBoard      int
		fromIndex    int
		destinations uint64
		want         []Move
	}{
		{
			"NoDestinations_Success",
			nil,
			WhiteKnight,
			WhiteKnight,
			toIndex("g1"),
			0x0,
			nil,
		},
		{
			"SingleDestination_Success",
			nil,
			WhiteKnight,
			WhiteKnight,
			toIndex("g1"),
			0x1 << uint64(toIndex("f3")),
			[]Move{
				{FromBoard: WhiteKnight, FromIndex: toIndex("g1"), ToBoard: WhiteKnight, ToIndex: toIndex("f3")},
			},
		},
		{
			"MultipleDestinations_AscendingIndexOrder_Success",
			nil,
			WhiteKnight,
			WhiteKnight,
			toIndex("g1"),
			(0x1 << uint64(toIndex("e2"))) | (0x1 << uint64(toIndex("h3"))) | (0x1 << uint64(toIndex("f3"))),
			[]Move{
				{FromBoard: WhiteKnight, FromIndex: toIndex("g1"), ToBoard: WhiteKnight, ToIndex: toIndex("e2")},
				{FromBoard: WhiteKnight, FromIndex: toIndex("g1"), ToBoard: WhiteKnight, ToIndex: toIndex("h3")},
				{FromBoard: WhiteKnight, FromIndex: toIndex("g1"), ToBoard: WhiteKnight, ToIndex: toIndex("f3")},
			},
		},
		{
			"ExistingMovesPreserved_Success",
			[]Move{
				{Castling: WhiteKingSide, FromBoard: WhiteKing, FromIndex: toIndex("e1"), ToBoard: WhiteKing, ToIndex: toIndex("g1")},
			},
			WhiteQueen,
			WhiteQueen,
			toIndex("d1"),
			0x1 << uint64(toIndex("d2")),
			[]Move{
				{Castling: WhiteKingSide, FromBoard: WhiteKing, FromIndex: toIndex("e1"), ToBoard: WhiteKing, ToIndex: toIndex("g1")},
				{FromBoard: WhiteQueen, FromIndex: toIndex("d1"), ToBoard: WhiteQueen, ToIndex: toIndex("d2")},
			},
		},
		{
			"UpperIndexBoundary_Success",
			nil,
			WhiteQueen,
			WhiteQueen,
			toIndex("a1"),
			0x1 << uint64(toIndex("a8")),
			[]Move{
				{FromBoard: WhiteQueen, FromIndex: toIndex("a1"), ToBoard: WhiteQueen, ToIndex: toIndex("a8")},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendDestinationMoves(tt.moves, tt.fromBoard, tt.toBoard, tt.fromIndex, tt.destinations)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("appendDestinationMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_appendSourceMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		moves     []Move
		fromBoard int
		toBoard   int
		toIndex   int
		sources   uint64
		want      []Move
	}{
		{
			"NoSources_Success",
			nil,
			WhiteRook,
			WhiteRook,
			toIndex("e4"),
			0x0,
			nil,
		},
		{
			"SingleSource_Success",
			nil,
			WhiteRook,
			WhiteRook,
			toIndex("a8"),
			0x1 << uint64(toIndex("a1")),
			[]Move{
				{FromBoard: WhiteRook, FromIndex: toIndex("a1"), ToBoard: WhiteRook, ToIndex: toIndex("a8")},
			},
		},
		{
			"MultipleSources_AscendingIndexOrder_Success",
			nil,
			WhiteRook,
			WhiteRook,
			toIndex("e4"),
			(0x1 << uint64(toIndex("a4"))) | (0x1 << uint64(toIndex("h4"))),
			[]Move{
				{FromBoard: WhiteRook, FromIndex: toIndex("h4"), ToBoard: WhiteRook, ToIndex: toIndex("e4")},
				{FromBoard: WhiteRook, FromIndex: toIndex("a4"), ToBoard: WhiteRook, ToIndex: toIndex("e4")},
			},
		},
		{
			"LowerIndexBoundary_Success",
			nil,
			WhiteRook,
			WhiteRook,
			toIndex("h8"),
			0x1 << uint64(toIndex("h1")),
			[]Move{
				{FromBoard: WhiteRook, FromIndex: toIndex("h1"), ToBoard: WhiteRook, ToIndex: toIndex("h8")},
			},
		},
		{
			"UpperIndexBoundary_Success",
			nil,
			WhiteRook,
			WhiteRook,
			toIndex("a1"),
			0x1 << uint64(toIndex("a8")),
			[]Move{
				{FromBoard: WhiteRook, FromIndex: toIndex("a8"), ToBoard: WhiteRook, ToIndex: toIndex("a1")},
			},
		},
		{
			"ExistingMovesPreserved_Success",
			[]Move{
				{Castling: WhiteKingSide, FromBoard: WhiteKing, FromIndex: toIndex("e1"), ToBoard: WhiteKing, ToIndex: toIndex("g1")},
			},
			WhiteRook,
			WhiteRook,
			toIndex("e4"),
			0x1 << uint64(toIndex("h4")),
			[]Move{
				{Castling: WhiteKingSide, FromBoard: WhiteKing, FromIndex: toIndex("e1"), ToBoard: WhiteKing, ToIndex: toIndex("g1")},
				{FromBoard: WhiteRook, FromIndex: toIndex("h4"), ToBoard: WhiteRook, ToIndex: toIndex("e4")},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendSourceMoves(tt.moves, tt.fromBoard, tt.toBoard, tt.toIndex, tt.sources)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("appendSourceMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_appendPawnCaptureMoves(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		moves   []Move
		sources uint64
		toIndex int
		want    []Move
	}{
		{
			"NoSources_Success",
			nil,
			0x0,
			toIndex("d5"),
			nil,
		},
		{
			"SingleCapture_Success",
			nil,
			0x1 << uint64(toIndex("e4")),
			toIndex("d5"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("e4"), ToBoard: WhitePawn, ToIndex: toIndex("d5")},
			},
		},
		{
			"MultipleSources_AscendingIndexOrder_Success",
			nil,
			(0x1 << uint64(toIndex("e4"))) | (0x1 << uint64(toIndex("c4"))),
			toIndex("d5"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("e4"), ToBoard: WhitePawn, ToIndex: toIndex("d5")},
				{FromBoard: WhitePawn, FromIndex: toIndex("c4"), ToBoard: WhitePawn, ToIndex: toIndex("d5")},
			},
		},
		{
			"PromotionCapture_UpperBoundary_Success",
			nil,
			0x1 << uint64(toIndex("b7")),
			toIndex("a8"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("b7"), ToBoard: WhiteQueen, ToIndex: toIndex("a8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("b7"), ToBoard: WhiteRook, ToIndex: toIndex("a8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("b7"), ToBoard: WhiteBishop, ToIndex: toIndex("a8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("b7"), ToBoard: WhiteKnight, ToIndex: toIndex("a8")},
			},
		},
		{
			"PromotionCapture_LowerBoundary_Success",
			nil,
			0x1 << uint64(toIndex("g7")),
			toIndex("h8"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("g7"), ToBoard: WhiteQueen, ToIndex: toIndex("h8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("g7"), ToBoard: WhiteRook, ToIndex: toIndex("h8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("g7"), ToBoard: WhiteBishop, ToIndex: toIndex("h8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("g7"), ToBoard: WhiteKnight, ToIndex: toIndex("h8")},
			},
		},
		{
			"MultiplePromotionSources_Success",
			nil,
			(0x1 << uint64(toIndex("c7"))) | (0x1 << uint64(toIndex("a7"))),
			toIndex("b8"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("c7"), ToBoard: WhiteQueen, ToIndex: toIndex("b8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("c7"), ToBoard: WhiteRook, ToIndex: toIndex("b8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("c7"), ToBoard: WhiteBishop, ToIndex: toIndex("b8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("c7"), ToBoard: WhiteKnight, ToIndex: toIndex("b8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("a7"), ToBoard: WhiteQueen, ToIndex: toIndex("b8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("a7"), ToBoard: WhiteRook, ToIndex: toIndex("b8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("a7"), ToBoard: WhiteBishop, ToIndex: toIndex("b8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("a7"), ToBoard: WhiteKnight, ToIndex: toIndex("b8")},
			},
		},
		{
			"ExistingMovesPreserved_Success",
			[]Move{
				{Castling: WhiteKingSide, FromBoard: WhiteKing, FromIndex: toIndex("e1"), ToBoard: WhiteKing, ToIndex: toIndex("g1")},
			},
			0x1 << uint64(toIndex("e4")),
			toIndex("d5"),
			[]Move{
				{Castling: WhiteKingSide, FromBoard: WhiteKing, FromIndex: toIndex("e1"), ToBoard: WhiteKing, ToIndex: toIndex("g1")},
				{FromBoard: WhitePawn, FromIndex: toIndex("e4"), ToBoard: WhitePawn, ToIndex: toIndex("d5")},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendPawnCaptureMoves(tt.moves, tt.sources, tt.toIndex)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("appendPawnCaptureMoves() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_appendPawnMove(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		moves     []Move
		fromIndex int
		toIndex   int
		want      []Move
	}{
		{
			"SinglePush_Success",
			nil,
			toIndex("e2"),
			toIndex("e3"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("e2"), ToBoard: WhitePawn, ToIndex: toIndex("e3")},
			},
		},
		{
			"DoublePush_Success",
			nil,
			toIndex("e2"),
			toIndex("e4"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("e2"), ToBoard: WhitePawn, ToIndex: toIndex("e4")},
			},
		},
		{
			"LastNonPromotionRank_Success",
			nil,
			toIndex("a6"),
			toIndex("a7"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("a6"), ToBoard: WhitePawn, ToIndex: toIndex("a7")},
			},
		},
		{
			"Promotion_LowerBoundary_Success",
			nil,
			toIndex("h7"),
			toIndex("h8"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("h7"), ToBoard: WhiteQueen, ToIndex: toIndex("h8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("h7"), ToBoard: WhiteRook, ToIndex: toIndex("h8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("h7"), ToBoard: WhiteBishop, ToIndex: toIndex("h8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("h7"), ToBoard: WhiteKnight, ToIndex: toIndex("h8")},
			},
		},
		{
			"Promotion_UpperBoundary_Success",
			nil,
			toIndex("b7"),
			toIndex("a8"),
			[]Move{
				{FromBoard: WhitePawn, FromIndex: toIndex("b7"), ToBoard: WhiteQueen, ToIndex: toIndex("a8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("b7"), ToBoard: WhiteRook, ToIndex: toIndex("a8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("b7"), ToBoard: WhiteBishop, ToIndex: toIndex("a8")},
				{FromBoard: WhitePawn, FromIndex: toIndex("b7"), ToBoard: WhiteKnight, ToIndex: toIndex("a8")},
			},
		},
		{
			"ExistingMovesPreserved_Success",
			[]Move{
				{Castling: WhiteKingSide, FromBoard: WhiteKing, FromIndex: toIndex("e1"), ToBoard: WhiteKing, ToIndex: toIndex("g1")},
			},
			toIndex("e2"),
			toIndex("e3"),
			[]Move{
				{Castling: WhiteKingSide, FromBoard: WhiteKing, FromIndex: toIndex("e1"), ToBoard: WhiteKing, ToIndex: toIndex("g1")},
				{FromBoard: WhitePawn, FromIndex: toIndex("e2"), ToBoard: WhitePawn, ToIndex: toIndex("e3")},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendPawnMove(tt.moves, tt.fromIndex, tt.toIndex)
			if !reflect.DeepEqual(tt.want, got) {
				t.Errorf("appendPawnMove() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_abs(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		a    int
		want int
	}{
		{
			"Positive_Success",
			42,
			42,
		},
		{
			"Negative_Success",
			-42,
			42,
		},
		{
			"Zero_Success",
			0,
			0,
		},
		{
			"NegativeOne_Boundary_Success",
			-1,
			1,
		},
		{
			"MaxInt_Boundary_Success",
			math.MaxInt,
			math.MaxInt,
		},
		{
			"NegativeMaxInt_Boundary_Success",
			-math.MaxInt,
			math.MaxInt,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := abs(tt.a)
			if tt.want != got {
				t.Errorf("abs() = %v, want %v", got, tt.want)
			}
		})
	}
}
