package engine

import "math/bits"

// ToIndex converts an algebraic square such as "e2" to a bitboard index. It is
// the exported form of toIndex.
func ToIndex(algebraic string) int {
	return toIndex(algebraic)
}

// ToAlgebraic converts a bitboard index to algebraic notation such as "e2".
// It is the exported form of toAlgebraic.
func ToAlgebraic(index int) string {
	return toAlgebraic(index)
}

// IsValidIndex reports whether index is a valid bitboard index in [0, 63].
func IsValidIndex(index int) bool {
	return isValidIndex(index)
}

// IsPieceAtIndex reports whether bitboard has a set bit at index.
func IsPieceAtIndex(bitboard uint64, index int) bool {
	return isPieceAtIndex(bitboard, index)
}

// GetRankIndex returns the rank index (0 for rank 1 .. 7 for rank 8) of a
// bitboard index.
func GetRankIndex(index int) int {
	return getRankIndex(index)
}

// GetFileIndex returns the file index (0 for file A .. 7 for file H) of a
// bitboard index.
func GetFileIndex(index int) int {
	return getFileIndex(index)
}

// FlipBoardThroughHorizontalAxis flips a bitboard through the horizontal axis.
// It is the exported form of flipBoardThroughHorizontalAxis for callers outside
// the engine package, such as the development tool in the web UI.
func FlipBoardThroughHorizontalAxis(bitboard uint64) uint64 {
	return flipBoardThroughHorizontalAxis(bitboard)
}

// PieceAt returns the piece kind at index, or -1 when the square is empty or
// index is out of range. A nil Chess is treated as an empty board.
func (chess *Chess) PieceAt(index int) int {
	if chess == nil || !isValidIndex(index) {
		return -1
	}
	for kind := WhitePawn; kind <= BlackKing; kind++ {
		if isPieceAtIndex(chess.Boards[kind], index) {
			return kind
		}
	}
	return -1
}

// ToggleBit flips the bit at index in bitboard. Callers must pass a valid
// index.
func ToggleBit(index int, bitboard *uint64) {
	*bitboard ^= 0x1 << index
}

// SetBits returns the indices of all set bits in bitboard in ascending order.
func SetBits(bitboard uint64) []int {
	result := make([]int, 0, bits.OnesCount64(bitboard))
	for bitboard != 0 {
		index := bits.TrailingZeros64(bitboard)
		result = append(result, index)
		bitboard &= bitboard - 1
	}
	return result
}
