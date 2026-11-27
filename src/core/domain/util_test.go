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
