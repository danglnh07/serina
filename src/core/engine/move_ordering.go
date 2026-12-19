package engine

// victimValue returns the value of the piece captured by move, or zero when the
// move is not a capture. The captured piece is not stored in Move, so it is
// looked up on the board. En passant is special: it captures a pawn that is not
// on the destination square.
func (chess *Chess) victimValue(move Move) int {
	// En passant: a pawn move to the en passant square, which is empty before
	// the capture. No other pawn move can reach that empty square, because the
	// pawn that could push onto it would have to stand on the square occupied
	// by the pawn that just double-pushed.
	if move.FromBoard%6 == WhitePawn &&
		move.ToIndex == chess.EnPassantTarget &&
		!isPieceAtIndex(chess.whites()|chess.blacks(), move.ToIndex) {
		return material[WhitePawn]
	}

	// Only the opponent's pieces can be captured. The opponent of a White
	// side to move owns the Black boards, and vice versa.
	base := BlackPawn
	if chess.SideToMove == Black {
		base = WhitePawn
	}
	for board := base; board < base+6; board++ {
		if isPieceAtIndex(chess.Boards[board], move.ToIndex) {
			return material[board%6]
		}
	}

	return 0
}

// isQuietMove reports whether move is neither a capture, a promotion nor a
// castling move. Quiet moves are the ones the killer and history heuristics
// remember.
func (chess *Chess) isQuietMove(move Move) bool {
	if move.Castling != 0 {
		return false
	}
	if move.ToBoard != move.FromBoard {
		return false // promotion
	}
	return chess.victimValue(move) == 0
}

// moveOrderScore ranks a move for the search. A higher score is searched
// earlier. The score only decides move order, never which moves are searched.
func (chess *Chess) moveOrderScore(move, ttMove Move, state *searchState, ply int) int {
	// The best move from the transposition table is usually the best move
	// again, so it is tried first even after a collision-free lookup.
	if move == ttMove {
		return orderTTMove
	}

	// Castling has no real from/to squares (they are left at zero), so handle
	// it before any square-based logic.
	if move.Castling != 0 {
		return orderCastle
	}

	// Promotions are almost always strong, so they are searched before quiet
	// moves and before most captures.
	if move.ToBoard != move.FromBoard {
		return orderPromotion + 10*material[move.ToBoard%6]
	}

	// Captures are ordered by MVV-LVA: prefer capturing a valuable piece with
	// a cheap one (PxQ before QxP). The attacker value is subtracted rather
	// than divided so the ordering is exact for the material values in use.
	if victim := chess.victimValue(move); victim > 0 {
		return orderCapture + 10*victim - material[move.FromBoard%6]
	}

	if state != nil {
		if ply >= 0 && ply < maxOrderPly {
			if move == state.killers[ply][0] {
				return orderKillerFirst
			}
			if move == state.killers[ply][1] {
				return orderKillerSecond
			}
		}

		side := 0
		if move.FromBoard >= BlackPawn {
			side = 1
		}
		if history := state.history[side][move.FromIndex][move.ToIndex]; history > 0 {
			return min(history, orderHistoryMax)
		}
	}

	return 0
}
