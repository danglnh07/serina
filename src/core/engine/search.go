package engine

// ttBound describes what a transposition table score means. Alpha-beta does
// not always compute the exact value of a position: it searches with a window
// (alpha, beta) and stops as soon as the value is known to be outside it.
//
//	result                meaning                           bound
//	alpha < score < beta  exact value                       ttExact
//	score >= beta         true value is at least score      ttLower (fail-high)
//	score <= alpha        true value is at most score       ttUpper (fail-low)
//
// Storing the bound keeps most of the table's information instead of throwing
// away every search that failed high or low. A stored score can only be used
// when its bound proves the result is still valid for the current window:
//
//   - ttExact: always usable, because the value is independent of the window.
//   - ttLower: usable only when score >= beta, i.e. the lower bound already
//     proves a beta cutoff. It cannot prove anything about alpha.
//   - ttUpper: usable only when score <= alpha, i.e. the upper bound already
//     proves the node cannot improve alpha. It cannot prove anything about beta.
//
// Example: a ttLower entry with score 150 is a cutoff for a window ending at
// beta = 120, but not for a window ending at beta = 200.
type ttBound uint8

const (
	// ttExact means the score is the exact value of the position.
	ttExact ttBound = iota

	// ttLower means the score is a lower bound: the search failed high, so the
	// real value is >= score.
	ttLower

	// ttUpper means the score is an upper bound: the search failed low, so the
	// real value is <= score.
	ttUpper
)

// Node is the entry of the search transposition table.
type Node struct {
	key   int64   // position key: Zobrist hash mixed with the halfmove clock
	move  Move    // best move found, also used for move ordering
	score int     // ply-independent score (see ttStorageScore)
	depth int     // remaining depth the position was searched with
	bound ttBound // what score means: exact value, lower bound or upper bound
}

// SearchTranspositionTable is the implementation transposition table for search
type SearchTranspositionTable struct {
	entries []Node
	TranspositionTableMetadata
}

// NewSearchTranspositionTable initialize a new SearchTranspositionTable.
// bits is used to determine the size of the table (2^bits)
func NewSearchTranspositionTable(bits int) TranspositionTable[Node] {
	size := int64(1) << bits
	return &SearchTranspositionTable{
		entries: make([]Node, size),
		mask:    size - 1,
	}
}

func (tt *SearchTranspositionTable) Probe(key int64) (Node, bool) {
	tt.probes++
	e := &tt.entries[key&tt.mask]
	if e.key == key {
		tt.hits++
		return *e, true
	}
	return Node{}, false
}

func (tt *SearchTranspositionTable) Store(entry Node) {
	tt.stores++
	tt.entries[entry.key&tt.mask] = entry
}

// searchTTKey returns the transposition table key for the current position.
// The halfmove clock is mixed in because the fifty-move rule is part of the
// position's value, but it is intentionally absent from chess.hash so that
// repetition history is not affected.
func (chess *Chess) searchTTKey(keys []int64) int64 {
	return chess.hash(keys) ^ int64(chess.Halfmove)*keys[802]
}

// ttStorageScore converts a score from the current node's perspective into the
// ply-independent form stored in the table.
func ttStorageScore(score, ply int) int {
	if score >= MateThreshold {
		return score + ply
	}
	if score <= -MateThreshold {
		return score - ply
	}
	return score
}

// ttSearchScore converts a stored score back to the current node's
// perspective.
func ttSearchScore(score, ply int) int {
	if score >= MateThreshold {
		return score - ply
	}
	if score <= -MateThreshold {
		return score + ply
	}
	return score
}

// storeSearchEntry stores an entry with the mate score adjusted for the ply at
// which it was found.
func storeSearchEntry(tt TranspositionTable[Node], key int64, move Move, score, depth, ply int, bound ttBound) {
	if tt == nil {
		return
	}

	tt.Store(Node{
		key:   key,
		move:  move,
		score: ttStorageScore(score, ply),
		depth: depth,
		bound: bound,
	})
}

// SearchOptions controls an interruptible search.
type SearchOptions struct {
	// Stop is checked at every node. When it returns true the search is
	// aborted. SearchWithOptions then reports Completed == false, and the
	// caller should fall back to the result of a previous shallow search.
	Stop func() bool
}

// SearchResult is the result of SearchWithOptions.
type SearchResult struct {
	Score     int
	Move      Move
	Nodes     int64
	Completed bool
}

// searchState carries per-search data through the recursive search.
type searchState struct {
	stop  func() bool
	nodes int64

	// killers holds the quiet moves that most recently caused a beta cutoff
	// at each ply. They are tried early because a move that refuted one
	// sibling often refutes its siblings as well.
	killers [maxOrderPly][2]Move

	// history scores quiet moves that caused a cutoff, indexed by side, from
	// and to square. It is a long-lived heuristic: unlike killers it survives
	// across plies and keeps a rough ranking of quiet moves that are usually
	// good.
	history [2][64][64]int

	// scores is the per-ply scratch buffer used to order the moves of one
	// node. Every ply has its own buffer because the moves of a node must stay
	// ordered while its children are searched.
	scores [maxOrderPly][maxOrderMoves]int
}

// Search searches the current position to depth and returns the score from the
// side-to-move's perspective together with the best move. A zero Move is
// returned when the position is terminal or when depth is zero.
//
// history must contain the Zobrist hashes of the positions before the current
// one, oldest first. It may be nil. The current position is appended
// internally, so a caller that tracks the game history should pass the history
// ending at the parent of the current position.
//
// keys must be the slice returned by the key initialization used by hash.
//
// tt may be nil. When it is not nil, it is used to cut the search short and to
// order moves. Entries are keyed by position and halfmove clock. Repetition
// draws are path-dependent, so a score computed along one path can, in rare
// cases, be reused along another path where that repetition is not available.
func (chess *Chess) Search(depth int, history []int64, keys []int64, tt TranspositionTable[Node]) (int, Move) {
	score, move, _ := chess.negamax(depth, 0, -Infinity, Infinity, history, keys, tt, &searchState{})
	return score, move
}

// SearchWithOptions searches like Search, but options.Stop can abort it. When
// the search completes, Completed is true. When it is aborted, Completed is
// false and the returned score and move must not be used.
func (chess *Chess) SearchWithOptions(depth int, history []int64, keys []int64, tt TranspositionTable[Node], options SearchOptions) SearchResult {
	state := &searchState{stop: options.Stop}
	score, move, completed := chess.negamax(depth, 0, -Infinity, Infinity, history, keys, tt, state)
	return SearchResult{
		Score:     score,
		Move:      move,
		Nodes:     state.nodes,
		Completed: completed,
	}
}

// Negamax is the recursive alpha-beta search. ply is the distance from the
// root and is used to score mates: a mate found sooner is better.
func (chess *Chess) Negamax(depth, ply, alpha, beta int, history []int64, keys []int64, tt TranspositionTable[Node]) (int, Move) {
	score, move, _ := chess.negamax(depth, ply, alpha, beta, history, keys, tt, &searchState{})
	return score, move
}

// negamax is the recursive alpha-beta search. It returns completed == false
// when the search was aborted by state.stop.
func (chess *Chess) negamax(depth, ply, alpha, beta int, history []int64, keys []int64, tt TranspositionTable[Node], state *searchState) (int, Move, bool) {
	if state != nil {
		state.nodes++
		if state.stop != nil && state.stop() {
			return 0, Move{}, false
		}
	}

	// Include the current position so ThreeFoldRepetition can see it. Appending
	// is safe across siblings: each child receives the history without its own
	// position, so a child's append cannot overwrite data that the parent or an
	// earlier sibling still needs.
	history = append(history, chess.hash(keys))

	// Draws depend on the path (repetition) or on the halfmove clock, not only
	// on the position key. They must be checked before the TT so a draw result
	// is never read from, or written to, the table.
	if chess.FiftyMoveRule() || chess.ThreeFoldRepetition(history, keys) {
		return 0, Move{}, true
	}

	key := chess.searchTTKey(keys)
	alphaOriginal, betaOriginal := alpha, beta
	var ttMove Move

	if tt != nil {
		if entry, ok := tt.Probe(key); ok {
			// The move is useful for ordering even when the stored score was
			// searched to a shallower depth and cannot be used for a cutoff.
			ttMove = entry.move

			if entry.depth >= depth {
				score := ttSearchScore(entry.score, ply)

				// An exact score is valid regardless of the window. A bound is
				// only usable when it already proves a cutoff in the current
				// window: a lower bound proves a beta cutoff, and an upper
				// bound proves that alpha cannot be improved.
				switch entry.bound {
				case ttExact:
					return score, entry.move, true
				case ttLower:
					if score >= beta {
						return score, entry.move, true
					}
				case ttUpper:
					if score <= alpha {
						return score, entry.move, true
					}
				}
			}
		}
	}

	// Generate the legal moves once. They are needed both to detect terminal
	// positions and to search. Generating them before the depth check is what
	// makes a mate at the horizon (depth == 0) be scored as mate.
	moves := chess.MoveGeneration()

	// Checkmate and stalemate are exact values, regardless of the remaining
	// depth.
	if len(moves) == 0 {
		if chess.IsChecked() {
			// The side to move is checkmated. Adding ply makes a mate found
			// later less bad for the losing side.
			score := -Mate + ply
			storeSearchEntry(tt, key, Move{}, score, depth, ply, ttExact)
			return score, Move{}, true
		}
		storeSearchEntry(tt, key, Move{}, 0, depth, ply, ttExact)
		return 0, Move{}, true // stalemate
	}

	if depth <= 0 {
		score := chess.evaluate()
		storeSearchEntry(tt, key, Move{}, score, depth, ply, ttExact)
		return score, Move{}, true
	}

	// Score the moves once, then pick the best remaining move on demand. A
	// cutoff usually happens after one or two moves, so ordering lazily avoids
	// paying for a full sort at every node. The TT move is always first. When
	// the per-ply buffers are unavailable (ply beyond maxOrderPly, or more
	// moves than the buffer holds) only the TT move is moved to the front, so
	// ordering degrades gracefully instead of failing.
	var scores []int
	if state != nil && ply >= 0 && ply < maxOrderPly && len(moves) <= maxOrderMoves {
		scores = state.scores[ply][:len(moves)]
		for i, move := range moves {
			scores[i] = chess.moveOrderScore(move, ttMove, state, ply)
		}
	} else if ttMove != (Move{}) {
		for i, move := range moves {
			if move == ttMove {
				moves[0], moves[i] = moves[i], moves[0]
				break
			}
		}
	}

	// Fail-soft alpha-beta.
	bestScore := -Infinity
	var bestMove Move

	for i := range moves {
		// Select the best remaining move. Swapping it into position i keeps the
		// searched prefix intact and only scans the unsearched tail, so a move
		// that cuts off immediately costs one scan of the tail.
		if scores != nil {
			best := i
			for j := i + 1; j < len(moves); j++ {
				if scores[j] > scores[best] {
					best = j
				}
			}
			if best != i {
				moves[i], moves[best] = moves[best], moves[i]
				scores[i], scores[best] = scores[best], scores[i]
			}
		}

		move := moves[i]
		child := chess.Clone()
		child.MakeMove(move)

		// The child is searched from the opponent's point of view, so its score
		// is negated. The window is mirrored as well.
		score, _, completed := child.negamax(depth-1, ply+1, -beta, -alpha, history, keys, tt, state)
		if !completed {
			return 0, Move{}, false
		}
		score = -score

		if score > bestScore {
			bestScore = score
			bestMove = move
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			state.recordCutoff(chess, move, depth, ply)
			break
		}
	}

	// Classify the result against the window this node was called with, not
	// against the alpha that may have been raised during the loop: the entry
	// describes the search that was requested, not the narrowed window.
	bound := ttExact
	if bestScore >= betaOriginal {
		bound = ttLower
	} else if bestScore <= alphaOriginal {
		bound = ttUpper
	}
	storeSearchEntry(tt, key, bestMove, bestScore, depth, ply, bound)

	return bestScore, bestMove, true
}

// recordCutoff updates the killer and history heuristics after a beta cutoff.
// Captures and promotions are not stored: their ordering already comes from
// material, and mixing them into the quiet-move heuristics would drown out the
// quiet moves these tables are meant to rank.
func (state *searchState) recordCutoff(chess *Chess, move Move, depth, ply int) {
	if state == nil || !chess.isQuietMove(move) {
		return
	}

	if ply >= 0 && ply < maxOrderPly && move != (Move{}) {
		if state.killers[ply][0] != move {
			state.killers[ply][1] = state.killers[ply][0]
			state.killers[ply][0] = move
		}
	}

	if move.FromIndex < 0 || move.FromIndex >= 64 || move.ToIndex < 0 || move.ToIndex >= 64 {
		return
	}

	side := 0
	if move.FromBoard >= BlackPawn {
		side = 1
	}
	history := &state.history[side][move.FromIndex][move.ToIndex]
	*history += depth * depth
	if *history > orderHistoryMax {
		*history = orderHistoryMax
	}
}
