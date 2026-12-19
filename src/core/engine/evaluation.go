package engine

import "math/bits"

// evaluatePieceSquare evaluate the piece-square point of the given bitboard
func evaluatePieceSquare(bitboard uint64, kind int, side int) int {
	var index, res int

	for bitboard != 0 {
		index = 63 - bits.TrailingZeros64(bitboard) // bitboard and normal array has reverse index
		if side == Black {
			res += pieceSquareTable[kind][flipIndexThroughHorizontalAxis(index)]
		} else {
			res += pieceSquareTable[kind][index]
		}
		clearBit(bits.TrailingZeros64(bitboard), &bitboard)
	}

	return res
}

// calculateBonus return the bonus point. See https://chessprogramming.org/Material#other-material-considerations
func (chess *Chess) calculateBonus(side int) int {
	offset := 0
	if side == Black {
		offset = 6
	}

	bonus := 0
	if bits.OnesCount64(chess.Boards[WhiteBishop+offset]) >= 2 {
		bonus += 66
	}
	if bits.OnesCount64(chess.Boards[WhiteKnight+offset]) >= 2 {
		bonus -= 64
	}
	if bits.OnesCount64(chess.Boards[WhiteRook+offset]) >= 2 {
		bonus -= 100
	}
	if bits.OnesCount64(chess.Boards[WhiteQueen+offset]) >= 2 {
		bonus -= 180
	}
	if bits.OnesCount64(chess.Boards[WhitePawn+offset]) == 0 {
		bonus -= 300
	}
	return bonus
}

// evaluate returns the score from the side-to-move's perspective (negamax).
// Here, we define that +1 is for White, 0 is neither side and -1 is for Black.
func (chess *Chess) evaluate() int {
	score := 0

	// Calculate score from White perspective. For Black, we negate the result

	// Calculate White side points (material, piece-square, bonus)
	for i := WhitePawn; i <= WhiteKing; i++ {
		bb := chess.Boards[i]
		score += bits.OnesCount64(bb) * material[i]
		score += evaluatePieceSquare(bb, i, White)
	}
	score += chess.calculateBonus(White)

	// Calculate Black side points (material, piece-square, bonus)
	for i := BlackPawn; i <= BlackKing; i++ {
		kind := i - 6
		bb := chess.Boards[i]
		score -= bits.OnesCount64(bb) * material[kind]
		score -= evaluatePieceSquare(bb, kind, Black)
	}
	score -= chess.calculateBonus(Black)

	if chess.SideToMove == Black {
		score = -score
	}

	return score
}
