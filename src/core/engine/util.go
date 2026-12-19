package engine

import (
	"fmt"
	"math/bits"
	"strings"
)

// isValidIndex check if a bitboard index is valid. A valid index in range [0, 63]
func isValidIndex(index int) bool {
	return index >= 0 && index <= 63
}

// clearBit clear a bit (set bit to 0) of bitboard at a specific index.
// Callers must pass a valid index.
func clearBit(index int, bitboard *uint64) {
	// bitboard = bitboard AND (NOT(0x1 << index))
	*bitboard &= ^(0x1 << index)
}

// setBit set a bit (set bit to 1) of bitboard at a specific index.
// Callers must pass a valid index.
func setBit(index int, bitboard *uint64) {
	// bitboard = bitboard OR (0x1 << index)
	*bitboard |= 0x1 << index
}

// getBitboardRepresentation convert an uint64 number to a bitboard string visualize representation.
// See docs.go for detail bitboard implementation
func getBitboardRepresentation(bitboard uint64) string {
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

// hyperbolaQuintessence use Hyperbola Quintessence to calculate the rayline of
// a sliding piece (rook, bishop, queen).
func hyperbolaQuintessence(o uint64, r uint64, mask uint64) uint64 {
	return ((o&mask - 2*r) ^ bits.Reverse64(bits.Reverse64(o&mask)-2*bits.Reverse64(r))) & mask
}

// toIndex convert an algebraic notation (e.g. A1, h3, g7, etc.) to a bitboard index.
// This function is case-insensitive. Callers must pass a valid notation.
func toIndex(algebraic string) int {
	algebraic = strings.ToLower(algebraic)
	return (8 * int(algebraic[1]-'0')) - int(algebraic[0]-'a') - 1
}

// toAlgebraic convert a bitboard index to algebraic notation (e.g. a1, h3, g7, etc.).
// Note that the result is in lowercase. Callers must pass a valid index.
func toAlgebraic(index int) string {
	return fmt.Sprintf("%c%d", 'h'-rune(index%8), 1+index/8)
}

// isPieceAtIndex check if given a bitboard, is a piece staying at a specific index.
// Callers must pass a valid index.
func isPieceAtIndex(bitboard uint64, index int) bool {
	return (bitboard >> uint64(index) & 0x1) == 0x1
}

// getRankIndex return a rank index (from 0 (= Rank 1) to 7 (= Rank 8)) using a bitboard index.
// Callers must pass a valid index.
func getRankIndex(index int) int {
	return index / 8
}

// getFileIndex return a file index (from 1 (= File A) to 8 (= File H)).
// Callers must pass a valid index.
func getFileIndex(index int) int {
	return 7 - index%8
}

// getDiagonalIndex return a diagonal index (from 0 to 14). Refer to docs.go
// to see the diagonal mapping. Callers must pass a valid index.
func getDiagonalIndex(index int) int {
	return 14 - (index/8 + index%8)
}

// getAntiDiagonalIndex return an anti-diagonal index (from 0 to 14). Refer to docs.go
// to see the anti-diagonal mapping. Callers must pass a valid index.
func getAntiDiagonalIndex(index int) int {
	return 7 - (index/8 - index%8)
}

// flipBoardThroughHorizontalAxis flip a bitboard through horizontal axis
func flipBoardThroughHorizontalAxis(bitboard uint64) uint64 {
	return (bitboard << 56) | // Map from RANK 1 to RANK 8
		((bitboard << 40) & RankMasks[6]) | // Map from RANK 2 to RANK 7
		((bitboard << 24) & RankMasks[5]) | // Map from RANK 3 to RANK 6
		((bitboard << 8) & RankMasks[4]) | // Map from RANK 4 to RANK 5
		((bitboard >> 8) & RankMasks[3]) | // Map from RANK 5 to RANK 4
		((bitboard >> 24) & RankMasks[2]) | // Map from RANK 6 to RANK 3
		((bitboard >> 40) & RankMasks[1]) | // Map from RANK 7 to RANK 2
		(bitboard >> 56) // Map from RANK 8 to RANK 1
}

// flipIndexThroughHorizontalAxis flip an index through horizontal axis.
// Callers must pass a valid index.
func flipIndexThroughHorizontalAxis(index int) int {
	return 8*(7-index/8) + index%8
}

// clearBitAcrossBoards clears the same index from every given bitboard.
func clearBitAcrossBoards(index int, bitboards ...*uint64) {
	for _, bitboard := range bitboards {
		clearBit(index, bitboard)
	}
}

// isAtSameRank reports whether two indices are on the same rank.
func isAtSameRank(index1, index2 int) bool {
	return index1/8 == index2/8
}

// isAtSameFile reports whether two indices are on the same file.
func isAtSameFile(index1, index2 int) bool {
	return index1%8 == index2%8
}

// isAtSameDiagonal reports whether two indices are on the same diagonal.
func isAtSameDiagonal(index1, index2 int) bool {
	return index1/8+index1%8 == index2/8+index2%8
}

// isAtSameAntiDiagonal reports whether two indices are on the same anti-diagonal.
func isAtSameAntiDiagonal(index1, index2 int) bool {
	return index1/8-index1%8 == index2/8-index2%8
}

// calculateRayAttackLine returns the squares strictly between min and max on
// the line identified by direction. Both endpoints are excluded.
func calculateRayAttackLine(min, max, direction int) uint64 {
	var rayline uint64
	switch direction {
	case Rank:
		rayline = RankMasks[min/8]
	case File:
		rayline = FileMasks[7-min%8]
	case Diagonal:
		rayline = DiagonalMasks[14-(min/8+min%8)]
	case AntiDiagonal:
		rayline = AntiDiagonalMasks[7-(min/8-min%8)]
	}

	return rayline & ((0x1 << max) - 1) & ^((0x1 << (min + 1)) - 1)
}

// appendDestinationMoves adds one move for every destination bit (same source, different destination).
func appendDestinationMoves(moves []Move, fromBoard, toBoard, fromIndex int, destinations uint64) []Move {
	for destinations != 0 {
		toIndex := bits.TrailingZeros64(destinations)
		moves = append(moves, Move{
			FromBoard: fromBoard,
			FromIndex: fromIndex,
			ToBoard:   toBoard,
			ToIndex:   toIndex,
		})
		clearBit(toIndex, &destinations)
	}

	return moves
}

// appendSourceMoves adds one move for every source bit (different source, same destination).
func appendSourceMoves(moves []Move, fromBoard, toBoard, toIndex int, sources uint64) []Move {
	for sources != 0 {
		fromIndex := bits.TrailingZeros64(sources)
		moves = append(moves, Move{
			FromBoard: fromBoard,
			FromIndex: fromIndex,
			ToBoard:   toBoard,
			ToIndex:   toIndex,
		})
		clearBit(fromIndex, &sources)
	}

	return moves
}

// appendPawnCaptureMoves adds one capture move for every source bit (different source, same destination)
// Moves to the last rank are expanded into the four promotions.
func appendPawnCaptureMoves(moves []Move, sources uint64, toIndex int) []Move {
	for sources != 0 {
		fromIndex := bits.TrailingZeros64(sources)
		moves = appendPawnMove(moves, fromIndex, toIndex)
		clearBit(fromIndex, &sources)
	}

	return moves
}

// appendPawnMove adds a White pawn move, expanding promotions into queen,
// rook, bishop and knight moves.
func appendPawnMove(moves []Move, fromIndex, toIndex int) []Move {
	if 56 <= toIndex && toIndex <= 63 {
		for _, toBoard := range [4]int{WhiteQueen, WhiteRook, WhiteBishop, WhiteKnight} {
			moves = append(moves, Move{
				FromBoard: WhitePawn,
				FromIndex: fromIndex,
				ToBoard:   toBoard,
				ToIndex:   toIndex,
			})
		}
		return moves
	}

	return append(moves, Move{
		FromBoard: WhitePawn,
		FromIndex: fromIndex,
		ToBoard:   WhitePawn,
		ToIndex:   toIndex,
	})
}

// abs calculate the absolute value of an integer.
// Note that, this function may have some overflow issue with max/min
// integer value (which is why Go doesn't have a built-in function for abs int),
// but since the engine didn't deal with such number, it's acceptable.
func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
