package engine

import (
	"fmt"
	"math/bits"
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
