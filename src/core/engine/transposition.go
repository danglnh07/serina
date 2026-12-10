package engine

import (
	"math/bits"
	"math/rand"
)

var keys = make([]int64, KeySize)

// InitKeys init the keys used for transposition table
func (chess *Chess) InitKeys() {
	for i := range KeySize {
		keys[i] = rand.Int63()
	}
}

// generateTableKey generate the transposition table key using Zobrist hashing
func (chess *Chess) generateTableKey(depth int) int64 {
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

	return result ^ keys[802+depth]
}

// entry is the transposition table entry
type entry struct {
	key   int64
	count int
}

// TranspositionTable implement transposition table as an array instead of hash map.
type TranspositionTable struct {
	// entries is the array of entries of table
	entries []entry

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

// NewTranspositionTable initialize a new TranspositionTable.
// bits is used to determine the size of the table (2^bits)
func NewTranspositionTable(bits int) *TranspositionTable {
	size := int64(1) << bits
	return &TranspositionTable{
		entries: make([]entry, size),
		mask:    size - 1,
	}
}

// Probe check if an entry exist by a key. Return the entry (nil if not found)
// and a boolean flag (true if found, false otherwise).
// probes will be increased regardless of hit or miss
func (tt *TranspositionTable) Probe(key int64) (*entry, bool) {
	tt.probes++
	e := &tt.entries[key&tt.mask]
	if e.key == key {
		tt.hits++
		return e, true
	}
	return nil, false
}

// Store store an entry to the transposition table.
func (tt *TranspositionTable) Store(entry entry) {
	tt.stores++
	tt.entries[entry.key&tt.mask] = entry
}
