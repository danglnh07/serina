package engine_test

import (
	"math"
	"math/rand"
	"testing"

	engine "serina/src/core/domain"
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
			got := engine.IsValidIndex(tt.index)
			if got != tt.want {
				t.Errorf("IsValidIndex() = %v, want %v", got, tt.want)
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
		wantErr  bool
	}{
		{
			"ClearBit_Success",
			34,
			new(uint64(rand.Int63n(math.MaxInt64))),
			false,
		},
		{
			"ClearBit_Boundary_Lower_Success",
			0,
			new(uint64(rand.Int63n(math.MaxInt64))),
			false,
		},
		{
			"ClearBit_Boundary_Upper_Success",
			63,
			new(uint64(rand.Int63n(math.MaxInt64))),
			false,
		},
		{
			"ClearBit_Boundary_Lower_Failure",
			-1,

			new(uint64(rand.Int63n(math.MaxInt64))),
			true,
		},
		{
			"ClearBit_Boundary_Upper_Success",
			64,
			new(uint64(rand.Int63n(math.MaxInt64))),
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Get the old value of bitboard before clearing bit
			oldbb := *tt.bitboard

			gotErr := engine.ClearBit(tt.index, tt.bitboard)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ClearBit() failed: %v", gotErr)
				}

				// Business rule: if error the bitboard should not be modified
				if oldbb != *tt.bitboard {
					t.Errorf("ClearBit() failed: bitboard was modified when error is returned")
				}

				return
			}
			if tt.wantErr {
				t.Fatal("ClearBit() succeeded unexpectedly")
			}

			mask := uint64(0x1) << uint64(tt.index)

			// Business rule check: clear bit should make the bit at that specific index
			// to 0
			if *tt.bitboard&mask != 0 {
				t.Errorf("ClearBit() failed: the bit at index %d is not 0", tt.index)
			}

			// Business rule: clear bit must affect the bit at 'index', other bits should
			// preserver their value -> newbb OR mask = oldbb OR mask (mask = 1 << index)
			if *tt.bitboard|mask != oldbb|mask {
				t.Error("ClearBit() failed: other bits aside from index was modified")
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
		wantErr  bool
	}{
		{
			"SetBit_Success",
			34,
			new(uint64(rand.Int63n(math.MaxInt64))),
			false,
		},
		{
			"SetBit_Boundary_Lower_Success",
			0,
			new(uint64(rand.Int63n(math.MaxInt64))),
			false,
		},
		{
			"SetBit_Boundary_Upper_Success",
			63,
			new(uint64(rand.Int63n(math.MaxInt64))),
			false,
		},
		{
			"SetBit_Boundary_Lower_Failure",
			-1,

			new(uint64(rand.Int63n(math.MaxInt64))),
			true,
		},
		{
			"SetBit_Boundary_Upper_Success",
			64,
			new(uint64(rand.Int63n(math.MaxInt64))),
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldbb := *tt.bitboard
			gotErr := engine.SetBit(tt.index, tt.bitboard)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("SetBit() failed: %v", gotErr)
				}

				// Business rule: if error the bitboard should not be modified
				if oldbb != *tt.bitboard {
					t.Errorf("ClearBit() failed: bitboard was modified when error is returned")
				}

				return
			}
			if tt.wantErr {
				t.Fatal("SetBit() succeeded unexpectedly")
			}

			mask := uint64(0x1) << uint64(tt.index)

			// Business rule check: set bit should make the bit at that specific index
			// to 0
			if *tt.bitboard&mask != mask {
				t.Errorf("SetBit() failed: the bit at index %d is not 1", tt.index)
			}

			// Business rule: set bit must affect the bit at 'index', other bits should
			// preserver their value -> newbb OR mask = oldbb OR mask (mask = 1 << index)
			if *tt.bitboard|mask != oldbb|mask {
				t.Error("SetBit() failed: other bits aside from index was modified")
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
			got := engine.HyperbolaQuintessence(tt.o, tt.r, tt.mask)
			if got != tt.want {
				t.Logf("Expected bitboard: \n%s", engine.GetBitboardRepresentation(tt.want))
				t.Logf("Expected bitboard: \n%s", engine.GetBitboardRepresentation(got))
				t.Errorf("HyperbolaQuintessence() = %v, want %v", got, tt.want)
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
		wantErr   bool
	}{
		{
			"ToIndex_Success",
			"a5",
			39,
			false,
		},
		{
			"ToIndex_Boundary_Lower_Success",
			"H1",
			0,
			false,
		},
		{
			"ToIndex_Boundary_Upper_Success",
			"a8",
			63,
			false,
		},
		{
			"ToIndex_Failure",
			"a9",
			-1,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := engine.ToIndex(tt.algebraic)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ToIndex() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ToIndex() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("ToIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToAlgebraic(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index   int
		want    string
		wantErr bool
	}{
		{
			"ToAlgebraic_Success",
			39,
			"a5",
			false,
		},
		{
			"ToAlgebraic_Boundary_Lower_Success",
			0,
			"h1",
			false,
		},
		{
			"ToAlgebraic_Boundary_Upper_Success",
			63,
			"a8",
			false,
		},
		{
			"ToAlgebraic_Boundary_Lower_Failure",
			-1,
			"",
			true,
		},
		{
			"ToAlgebraic_Boundary_Upper_Failure",
			64,
			"",
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := engine.ToAlgebraic(tt.index)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ToAlgebraic() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ToAlgebraic() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("ToAlgebraic() = %v, want %v", got, tt.want)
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
		wantErr  bool
	}{
		{
			"IsPieceAtIndex_Single_Piece_Success",
			uint64(64),
			6,
			true,
			false,
		},
		{
			"IsPieceAtIndex_Multiple_Pieces_Success",
			uint64(16 + 128 + 1024 + 4),
			4,
			true,
			false,
		},
		{
			"IsPieceAtIndex_Boundary_Lower_Success",
			uint64(1),
			0,
			true,
			false,
		},
		{
			"IsPieceAtIndex_Boundary_Upper_Success",
			uint64(1 << 63),
			63,
			true,
			false,
		},
		{
			"IsPieceAtIndex_Boundary_Lower_Failure",
			uint64(1),
			-1,
			false,
			true,
		},
		{
			"IsPieceAtIndex_Boundary_Upper_Failure",
			uint64(1 << 63),
			64,
			false,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := engine.IsPieceAtIndex(tt.bitboard, tt.index)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("IsPieceAtIndex() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("IsPieceAtIndex() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("IsPieceAtIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetRankIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index   int
		want    int
		wantErr bool
	}{
		{
			"TestGetRankIndex_Success",
			37,
			4,
			false,
		},
		{
			"TestGetRankIndex_Boundary_Lower_Success",
			0,
			0,
			false,
		},
		{
			"TestGetRankIndex_Boundary_Upper_Success",
			63,
			7,
			false,
		},
		{
			"TestGetRankIndex_Boundary_Lower_Failure",
			-1,
			-1,
			true,
		},
		{
			"TestGetRankIndex_Boundary_Upper_Failure",
			64,
			-1,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := engine.GetRankIndex(tt.index)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetRankIndex() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetRankIndex() succeeded unexpectedly")
			}

			if got != tt.want {
				t.Errorf("GetRankIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetFileIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index   int
		want    int
		wantErr bool
	}{
		{
			"TestGetFileIndex_Success",
			37,
			2,
			false,
		},
		{
			"TestGetFileIndex_Boundary_Lower_Success",
			0,
			7,
			false,
		},
		{
			"TestGetFileIndex_Boundary_Upper_Success",
			63,
			0,
			false,
		},
		{
			"TestGetFileIndex_Boundary_Lower_Failure",
			-1,
			-1,
			true,
		},
		{
			"TestGetFileIndex_Boundary_Upper_Failure",
			64,
			-1,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := engine.GetFileIndex(tt.index)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetFileIndex() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetFileIndex() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("GetFileIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetDiagonalIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index   int
		want    int
		wantErr bool
	}{
		{
			"TestGetDiagonalIndex_Success",
			37,
			5,
			false,
		},
		{
			"TestGetDiagonalIndex_Boundary_Lower_Success",
			0,
			14,
			false,
		},
		{
			"TestGetDiagnonalIndex_Boundary_Upper_Success",
			63,
			0,
			false,
		},
		{
			"TestGetDiagonalIndex_Boundary_Lower_Failure",
			-1,
			-1,
			true,
		},
		{
			"TestGetDiagonalIndex_Boundary_Upper_Failure",
			64,
			-1,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := engine.GetDiagonalIndex(tt.index)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetDiagonalIndex() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetDiagonalIndex() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("GetDiagonalIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetAntiDiagonalIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index   int
		want    int
		wantErr bool
	}{
		{
			"TestGetAntiDiagonallIndex_Success",
			37,
			8,
			false,
		},
		{
			"TestGetAntiDiagonalIndex_Boundary_Lower_Success",
			0,
			7,
			false,
		},
		{
			"TestGetAntiDiagonalIndex_Boundary_Upper_Success",
			63,
			7,
			false,
		},
		{
			"TestGetAntiDiagonalIndex_Boundary_Lower_Failure",
			-1,
			-1,
			true,
		},
		{
			"TestGetAntiDiagonalIndex_Boundary_Upper_Failure",
			64,
			-1,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := engine.GetAntiDiagonalIndex(tt.index)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetAntiDiagonalIndex() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetAntiDiagonalIndex() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("GetAntiDiagonalIndex() = %v, want %v", got, tt.want)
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
			got := engine.FlipBoardThroughHorizontalAxis(tt.bitboard)
			if got != tt.want {
				t.Errorf("FlipBoardThroughHorizontalAxis() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFlipIndexThroughHorizontalAxis(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		index   int
		want    int
		wantErr bool
	}{
		// The file part (index % 8) must be preserved while the rank part
		// (index / 8) is mirrored: 0 <-> 7, 1 <-> 6, 2 <-> 5, 3 <-> 4.
		{
			"FlipIndex_Success",
			37, 29, false,
		},
		{
			"FlipIndex_Boundary_Lower_Success",
			0, 56, false,
		},
		{
			"FlipIndex_Boundary_Upper_Success",
			63, 7, false,
		},
		{
			"FlipIndex_Boundary_Lower_Failure",
			-1, -1, true,
		},
		{
			"FlipIndex_Boundary_Upper_Failure",
			64, -1, true,
		},
		{
			"FlipIndex_H1_Success",
			0, 56, false,
		},
		{
			"FlipIndex_A1_Success",
			7, 63, false,
		},
		{
			"FlipIndex_H2_Success",
			8, 48, false,
		},
		{
			"FlipIndex_E4_Success",
			27, 35, false,
		},
		{
			"FlipIndex_E5_Success",
			35, 27, false,
		},
		{
			"FlipIndex_A4_Success",
			31, 39, false,
		},
		{
			"FlipIndex_H5_Success",
			32, 24, false,
		},
		{
			"FlipIndex_A7_Success",
			55, 15, false,
		},
		{
			"FlipIndex_H8_Success",
			56, 0, false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := engine.FlipIndexThroughHorizontalAxis(tt.index)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("FlipIndexThroughHorizontalAxis() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("FlipIndexThroughHorizontalAxis() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("FlipIndexThroughHorizontalAxis() = %v, want %v", got, tt.want)
			}
		})
	}
}
