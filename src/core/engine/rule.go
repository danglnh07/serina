package engine

import "math/bits"

// pieceBoard returns the bitboard of a piece kind for a side.
// kind is a canonical piece kind (WhitePawn..WhiteKing); a Black*
// constant is also accepted because it is normalized to its White
// counterpart.
func (chess *Chess) pieceBoard(kind, side int) uint64 {
	offset := 0
	if side == Black {
		offset = 6
	}
	return chess.Boards[offset+kind%6]
}

// rule returns the attack bitboard of a single piece of kind at index.
// The rule is side-dependent only for pawns because pawn attacks are
// directional; all other pieces attack symmetrically.
func (chess *Chess) rule(kind, side, index int) uint64 {
	switch kind % 6 {
	case WhitePawn:
		return pawnAttackMask(side, index)
	case WhiteRook:
		return chess.hAndVMove(index)
	case WhiteKnight:
		return KnightAttack[index]
	case WhiteBishop:
		return chess.dAndAntiD(index)
	case WhiteQueen:
		return chess.hAndVMove(index) | chess.dAndAntiD(index)
	case WhiteKing:
		return KingAttack[index]
	}
	return 0
}

// attacks returns the union of rule(...) for every piece in pieces,
// restricted to mask. pieces may be a temporary/filtered piece board.
func (chess *Chess) attacks(kind, side int, pieces, mask uint64) uint64 {
	kind %= 6
	if kind == WhitePawn {
		return pawnAttacks(pieces, side) & mask
	}

	var result uint64
	for pieces != 0 {
		index := bits.TrailingZeros64(pieces)
		result |= chess.rule(kind, side, index) & mask
		pieces &= pieces - 1
	}
	return result
}

// attackersTo returns the pieces in "pieces" that attack "target".
// pieces may be a temporary/filtered piece board.
func (chess *Chess) attackersTo(kind, side int, pieces uint64, target int) uint64 {
	// The idea of this function is based on the symmetric nature of chess:
	// if you applied the rule of the pieces to target, then all the pieces
	// that target can attack to are target's attackers
	if kind%6 == WhitePawn {
		return pawnAttackersTo(pieces, side, target)
	}
	return chess.rule(kind, side, target) & pieces
}

// pawnAttackMask returns the attack bitboard of a single pawn.
func pawnAttackMask(side, index int) uint64 {
	r := uint64(0x1) << index
	if side == White {
		return ((r << 9) & ^FileMasks[7]) | ((r << 7) & ^FileMasks[0])
	}
	return ((r >> 9) & ^FileMasks[0]) | ((r >> 7) & ^FileMasks[7])
}

// pawnAttacks returns the attack bitboard of all pawns in pieces.
func pawnAttacks(pieces uint64, side int) uint64 {
	if side == White {
		return ((pieces << 9) & ^FileMasks[7]) | ((pieces << 7) & ^FileMasks[0])
	}
	return ((pieces >> 9) & ^FileMasks[0]) | ((pieces >> 7) & ^FileMasks[7])
}

// pawnAttackersTo returns the pawns in pieces that attack target.
// Pawns are directional, so this is the reverse of pawnAttacks
// rather than rule(pawn, target).
func pawnAttackersTo(pieces uint64, side, target int) uint64 {
	targetBB := uint64(0x1) << target
	var origins uint64

	if side == White {
		if targetBB&FileMasks[7] == 0 {
			origins |= targetBB >> 9
		}
		if targetBB&FileMasks[0] == 0 {
			origins |= targetBB >> 7
		}
	} else {
		if targetBB&FileMasks[0] == 0 {
			origins |= targetBB << 9
		}
		if targetBB&FileMasks[7] == 0 {
			origins |= targetBB << 7
		}
	}

	return origins & pieces
}
