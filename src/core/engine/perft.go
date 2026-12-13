package engine

import "sync"

// generatePerftKey generate the transposition table key using Zobrist hashing
func (chess *Chess) generatePerftKey(depth int, keys []int64) int64 {
	return keys[803+depth] ^ chess.hash(keys)
}

// PerftEntry is the transposition table entry
type PerftEntry struct {
	key   int64
	count int
}

// PerftTranspositionTable implement transposition table used for Perft
type PerftTranspositionTable struct {
	// entries is the array of entries of table
	entries []PerftEntry

	TranspositionTableMetadata
}

// NewPerftTranspositionTable initialize a new PerftTranspositionTable.
// bits is used to determine the size of the table (2^bits)
func NewPerftTranspositionTable(bits int) TranspositionTable[PerftEntry] {
	size := int64(1) << bits
	return &PerftTranspositionTable{
		entries: make([]PerftEntry, size),
		mask:    size - 1,
	}
}

func (tt *PerftTranspositionTable) Probe(key int64) (PerftEntry, bool) {
	tt.probes++
	e := &tt.entries[key&tt.mask]
	if e.key == key {
		tt.hits++
		return *e, true
	}
	return PerftEntry{}, false
}

func (tt *PerftTranspositionTable) Store(entry PerftEntry) {
	tt.stores++
	tt.entries[entry.key&tt.mask] = entry
}

// Perft counts the leaf nodes of the legal move tree to the given depth. It
// uses position cloning rather than make/unmake and is single threaded.
func (chess *Chess) Perft(depth int, tt TranspositionTable[PerftEntry], keys []int64) int {
	if depth == 0 {
		return 1
	}

	// Since depth 1 is just the number of move available, counting
	// the moves and return is must faster than leverage to depth 0.
	// For example, default position at depth 6 has 119,060,324 nodes,
	// depth 7 has 3,195,901,860; so leverage to depth 0 would make this
	// function be called more than 3 billion times, which is way slower
	// than just count the moves length
	if depth == 1 {
		return len(chess.MoveGeneration())
	}

	// Look up transposition table
	key := chess.generatePerftKey(depth, keys)
	if val, ok := tt.Probe(key); ok {
		return val.count
	}

	// If miss, traverse to deeper depth
	count := 0
	for _, move := range chess.MoveGeneration() {
		clone := chess.Clone()
		clone.MakeMove(move)
		count += clone.Perft(depth-1, tt, keys)
	}

	// Store result in transposition table
	tt.Store(PerftEntry{key: key, count: count})

	return count
}

// DividePerft returns the perft result split by root move, together with the
// total node count.
func (chess *Chess) DividePerft(depth int, keys []int64) (map[string]int, int) {
	if depth <= 0 {
		return nil, 1
	}

	results := make(map[string]int)
	total := 0

	for _, move := range chess.MoveGeneration() {
		clone := chess.Clone()
		clone.MakeMove(move)
		count := clone.Perft(depth-1, NewPerftTranspositionTable(20), keys)
		total += count
		results[move.String()] = count
	}

	return results, total
}

// FastPerft returns the divide perft result using one goroutine per root move
// when the tree is large enough to justify it.
func (chess *Chess) FastPerft(depth int, keys []int64) (map[string]int, int) {
	if depth <= 3 {
		return chess.DividePerft(depth, keys)
	}

	var (
		wg     sync.WaitGroup
		mutex  sync.Mutex
		total  = 0
		result = make(map[string]int)
	)

	for _, move := range chess.MoveGeneration() {
		wg.Add(1)

		go func(move Move) {
			defer wg.Done()

			tt := NewPerftTranspositionTable(19)
			clone := chess.Clone()
			clone.MakeMove(move)
			count := clone.Perft(depth-1, tt, keys)

			mutex.Lock()
			result[move.String()] = count
			total += count
			mutex.Unlock()
		}(move)
	}

	wg.Wait()

	return result, total
}
