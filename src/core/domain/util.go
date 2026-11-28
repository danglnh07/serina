package engine

import (
	"fmt"
	"math/bits"
	"strings"
)

// IsValidIndex check if a bitboard index is valid. A valid index in in range [0, 63]
func IsValidIndex(index int) bool {
	return index >= 0 && index <= 63
}

// ClearBit clear a bit (set bit to 0) of bitboard at a specific index.
// If index is invalid, an error is returned. Note that this method
// modified the bitboard directly
func ClearBit(index int, bitboard *uint64) error {
	if !IsValidIndex(index) {
		return fmt.Errorf("invalid index: %d", index)
	}

	// bitboard = bitboard AND (NOT(0x1 << index))
	*bitboard &= ^(0x1 << index)
	return nil
}

// SetBit set a bit (set bit to 1) of bitboard at a specific index.
// If index is invalid, an error is returned. Note that this method
// modified the bitboard directly
func SetBit(index int, bitboard *uint64) error {
	if !IsValidIndex(index) {
		return fmt.Errorf("invalid index: %d", index)
	}

	// bitboard = bitboard OR (NOT(0x1 << index))
	*bitboard |= 0x1 << index
	return nil
}

// GetBitboardRepresentation convert an uint64 number to a bitboard string visualize representation.
// See docs.go for detail bitboard implementation
func GetBitboardRepresentation(bitboard uint64) string {
	str := ""
	for i := range 64 {
		str = fmt.Sprintf("%d", bitboard&0x1) + str
		if i%8 == 7 {
			str = "\n" + str
		}
		bitboard >>= 0x1
	}
	return str
}

// HyperbolaQuintessence use Hyperbola Quintessence to calculate the rayline of
// a sliding piece (rook, bishop, queen).
func HyperbolaQuintessence(o uint64, r uint64, mask uint64) uint64 {
	return ((o&mask - 2*r) ^ bits.Reverse64(bits.Reverse64(o&mask)-2*bits.Reverse64(r))) & mask
}

// ToIndex convert an algebraic notation (e.g. A1, h3, g7, etc.) to a bitboard index.
// This function is case-insensitive
func ToIndex(algebraic string) (int, error) {
	algebraic = strings.ToLower(algebraic)
	index := (8 * int(algebraic[1]-'0')) - int(algebraic[0]-'a') - 1

	if !IsValidIndex(index) {
		return -1, fmt.Errorf("invalid algebraic notation: %s", algebraic)
	}

	return index, nil
}

// ToAlgebraic convert a bitboard index to algebraic notation (e.g. a1, h3, g7, etc.).
// Note that the result is in lowercase
func ToAlgebraic(index int) (string, error) {
	if !IsValidIndex(index) {
		return "", fmt.Errorf("invalid index: %d", index)
	}
	return fmt.Sprintf("%c%d", 'h'-rune(index%8), 1+index/8), nil
}

// IsPieceAtIndex check if given a bitboard, is a piece staying at a specific index
func IsPieceAtIndex(bitboard uint64, index int) (bool, error) {
	if !IsValidIndex(index) {
		return false, fmt.Errorf("invalid index: %d", index)
	}
	return (bitboard >> uint64(index) & 0x1) == 0x1, nil
}

// GetRankIndex return a rank index (from 0 (= Rank 1) to 7 (= Rank 8)) using a bitboard index
func GetRankIndex(index int) (int, error) {
	if !IsValidIndex(index) {
		return -1, fmt.Errorf("invalid index: %d", index)
	}
	return index / 8, nil
}

// GetFileIndex return a file index (from 1 (= File A) to 8 (= File H))
func GetFileIndex(index int) (int, error) {
	if !IsValidIndex(index) {
		return -1, fmt.Errorf("invalid index: %d", index)
	}
	return 7 - index%8, nil
}

// GetDiagonalIndex return a diagonal index (from 0 to 14). Refer to docs.go
// to see the diagonal mapping
func GetDiagonalIndex(index int) (int, error) {
	if !IsValidIndex(index) {
		return -1, fmt.Errorf("invalid index: %d", index)
	}
	return 14 - (index/8 + index%8), nil
}

// GetAntiDiagonalIndex return an anti-diagonal index (from 0 to 14). Refer to docs.go
// to see the anti-diagonal mapping
func GetAntiDiagonalIndex(index int) (int, error) {
	if !IsValidIndex(index) {
		return -1, fmt.Errorf("invalid index: %d", index)
	}
	return 7 - (index/8 - index%8), nil
}

// PieceMapping map between a FEN notation of a chess piece with the constant piece value
var PieceMapping = map[rune]int{
	'P': WhitePawn,
	'R': WhiteRook,
	'N': WhiteKnight,
	'B': WhiteBishop,
	'Q': WhiteQueen,
	'K': WhiteKing,
	'p': BlackPawn,
	'r': BlackRook,
	'n': BlackKnight,
	'b': BlackBishop,
	'q': BlackQueen,
	'k': BlackKing,
}

// FlipBoardThroughHorizontalAxis flip a bitboard through horizontal axis
func FlipBoardThroughHorizontalAxis(bitboard uint64) uint64 {
	return (bitboard << 56) | // Map from RANK 1 to RANK 8
		((bitboard << 40) & RankMasks[6]) | // Map from RANK 2 to RANK 7
		((bitboard << 24) & RankMasks[5]) | // Map from RANK 3 to RANK 6
		((bitboard << 8) & RankMasks[4]) | // Map from RANK 4 to RANK 5
		((bitboard >> 8) & RankMasks[3]) | // Map from RANK 5 to RANK 4
		((bitboard >> 24) & RankMasks[2]) | // Map from RANK 6 to RANK 3
		((bitboard >> 40) & RankMasks[1]) | // Map from RANK 7 to RANK 2
		(bitboard >> 56) // Map from RANK 8 to RANK 1
}

// FlipIndexThroughHorizontalAxis flip an index through horizontal axis
func FlipIndexThroughHorizontalAxis(index int) (int, error) {
	if !IsValidIndex(index) {
		return -1, fmt.Errorf("invalid bitboard index: %d", index)
	}
	return 8*(7-index/8) + index%8, nil
}
