package engine

import (
	"math/bits"
)

// StateHash returns the Zobrist hash of the current position. It covers the
// bitboards, side to move, castling rights and en passant target, but not the
// move counters, so it is suitable for repetition detection.
func (chess *Chess) StateHash(keys []int64) int64 {
	return chess.hash(keys)
}

// hash generate a transposition table key using the curent chess state
// (bitboards, side to move, castling, en passant) with Zobrist hashing
func (chess *Chess) hash(keys []int64) int64 {
	var result int64

	for i := WhitePawn; i <= BlackKing; i++ {
		bb := chess.Boards[i]
		for bb != 0 {
			index := bits.TrailingZeros64(bb)
			result ^= keys[64*i+index]
			clearBit(index, &bb)
		}
	}

	switch chess.SideToMove {
	case White:
		result ^= keys[768]
	case Black:
		result ^= keys[769]
	}

	result ^= keys[770+chess.CastlingPrivilege]

	if chess.EnPassantTarget != -1 {
		fileIndex := getFileIndex(chess.EnPassantTarget)
		result ^= keys[778+fileIndex+chess.SideToMove]
	}

	return result
}

// TranspositionTableMetadata contains transposition table metadata
type TranspositionTableMetadata struct {
	// mask is the bitmask to limit the size of the entries slice. Since the
	// key is 64 bits, if we use the whole key size, then the entries slice size
	// would be 2^64, which would be too large. mask allow for adjust the size, though
	// the probability of collision may also increase
	mask int64

	// probes counts how many time the transposition table was looked up
	probes int64

	// hits count how many hit time
	hits int64

	// stores count how many entries is actually stored
	stores int64
}

// TranspositionTable implements transposition table as an 2^n array instead of a hashmap
type TranspositionTable[E any] interface {
	// Probe check if an entry exist by a key. Return the entry (default value if not found)
	// and a boolean flag (true if found, false otherwise).
	// probes will be increased regardless of hit or miss.
	Probe(key int64) (E, bool)

	// Store store an entry to the transposition table.
	Store(E)
}
