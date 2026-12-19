package engine

import "math/bits"

// whites return the bitboard of all white pieces
func (chess *Chess) whites() uint64 {
	var res uint64
	for i := WhitePawn; i <= WhiteKing; i++ {
		res |= chess.Boards[i]
	}
	return res
}

// blacks return the bitboard of all black pieces
func (chess *Chess) blacks() uint64 {
	var res uint64
	for i := BlackPawn; i <= BlackKing; i++ {
		res |= chess.Boards[i]
	}
	return res
}

// hAndVMove calculate and return the rayline in horizontal and
// vertical direction. Note that the rayline will also included the
// first obstacle on each direction, regardless of ally or enemy.
// Callers must pass a valid index.
func (chess *Chess) hAndVMove(index int) uint64 {
	r := uint64(0x1) << index
	o := chess.whites() | chess.blacks()
	rankIndex := getRankIndex(index)
	fileIndex := getFileIndex(index)
	return hyperbolaQuintessence(o, r, RankMasks[rankIndex]) | hyperbolaQuintessence(o, r, FileMasks[fileIndex])
}

// dAndAntiD calculate and return the rayline in diagonal and
// anti-diagonal direction. Note that the rayline will also included the
// first obstacle on each direction, regardless of ally or enemy.
// Callers must pass a valid index.
func (chess *Chess) dAndAntiD(index int) uint64 {
	r := uint64(0x1) << index
	o := chess.whites() | chess.blacks()
	diagonalIndex := getDiagonalIndex(index)
	antiDiagonalIndex := getAntiDiagonalIndex(index)
	return hyperbolaQuintessence(o, r, DiagonalMasks[diagonalIndex]) | hyperbolaQuintessence(o, r, AntiDiagonalMasks[antiDiagonalIndex])
}

// pawnEnPassantRules return an en passant attack bitboard of all pawns of one side.
// If side is undefined value, it would return 0
func (chess *Chess) pawnEnPassantRules(side int) uint64 {
	if side == White && 40 <= chess.EnPassantTarget && chess.EnPassantTarget <= 47 {
		return uint64(0x1) << chess.EnPassantTarget
	}

	if side == Black && 16 <= chess.EnPassantTarget && chess.EnPassantTarget <= 23 {
		return uint64(0x1) << chess.EnPassantTarget
	}

	return 0
}

// attackZone returns the union of every square attacked by the pieces of
// one side, restricted to mask. Callers must pass a valid side.
// Although this is called 'attackZone', it didn't include enpassant, since this
// method mostly used for king checked, and enpassant cannot checked a King
func (chess *Chess) attackZone(side int, mask uint64) uint64 {
	return chess.attacks(WhitePawn, side, chess.pieceBoard(WhitePawn, side), mask) |
		chess.attacks(WhiteRook, side, chess.pieceBoard(WhiteRook, side), mask) |
		chess.attacks(WhiteKnight, side, chess.pieceBoard(WhiteKnight, side), mask) |
		chess.attacks(WhiteBishop, side, chess.pieceBoard(WhiteBishop, side), mask) |
		chess.attacks(WhiteQueen, side, chess.pieceBoard(WhiteQueen, side), mask) |
		chess.attacks(WhiteKing, side, chess.pieceBoard(WhiteKing, side), mask)
}

// whiteKingDangerZone return the white king danger bitboard.
// Basically, white king danger zone is the potential attack zone of the black side,
// e.g. squares that will allow Black to attack the White King if it stays there.
// Note that, en passant can only capture enemy pawn, so en passant attack zone
// will not count
func (chess *Chess) whiteKingDangerZone() uint64 {
	// Get the zone where White King can go to, which is all squares that are occupied
	// by Black pieces, empty squares, and the current position
	whiteKingCanGo := ^chess.whites() | chess.Boards[WhiteKing]

	// Temporary remove the white king out of the board, so that the ray-line calculation
	// can be correct (ray-line will stop when it sees an obstacle)
	wk := chess.Boards[WhiteKing]
	chess.Boards[WhiteKing] = 0

	// Calculate danger zone caused by black pieces
	dangerZone := chess.attackZone(Black, whiteKingCanGo)

	// Restore white king value
	chess.Boards[WhiteKing] = wk

	return dangerZone
}

// whiteAttackZone returns the White pieces attack bitboard.
// Attack bitboard (attack zone) is basically the bitboard of
// squares that, if enemy pieces stay on it, they will get captured
func (chess *Chess) whiteAttackZone() uint64 {
	// Get the zone that white can attack to, which is basically
	// all squares that are not occupied by White pieces
	whiteCanGoTo := ^chess.whites()

	// Calculate attack zone of each piece types.
	// Note that, unlike the chess.WhiteKingDangerZone, this method
	// must also cover the attack zone of en passant
	return chess.attackZone(White, whiteCanGoTo) | chess.pawnEnPassantRules(White)
}

// isBlackKingChecked checks whether the Black side is being checked
func (chess *Chess) isBlackKingChecked() bool {
	// Basically, check if the black King is in the attack zone of white
	return (chess.Boards[BlackKing] & chess.whiteAttackZone()) != 0
}

// isWhiteKingChecked checks whether the White side is being checked.
func (chess *Chess) isWhiteKingChecked() bool {
	// Basically, check if the white King is in the attack zone of Black
	return (chess.Boards[WhiteKing] & chess.attackZone(Black, ^chess.blacks())) != 0
}

// calculateWhiteKingAttackers returns every Black piece attacking the White
// king, and a boolean flag whether any of them is a sliding piece.
func (chess *Chess) calculateWhiteKingAttackers() (uint64, bool) {
	// Get current White King position
	kingIndex := bits.TrailingZeros64(chess.Boards[WhiteKing])

	// Get attackers by type
	pawnAttackers := chess.attackersTo(WhitePawn, Black, chess.Boards[BlackPawn], kingIndex)
	rookAttackers := chess.attackersTo(WhiteRook, Black, chess.Boards[BlackRook], kingIndex)
	knightAttackers := chess.attackersTo(WhiteKnight, Black, chess.Boards[BlackKnight], kingIndex)
	bishopAttackers := chess.attackersTo(WhiteBishop, Black, chess.Boards[BlackBishop], kingIndex)
	queenAttackers := chess.attackersTo(WhiteQueen, Black, chess.Boards[BlackQueen], kingIndex)

	attackers := pawnAttackers | rookAttackers | knightAttackers | bishopAttackers | queenAttackers
	hasSlidingAttacker := rookAttackers|bishopAttackers|queenAttackers != 0

	return attackers, hasSlidingAttacker
}

// whiteKingMoves returns every legal king move for the White king.
func (chess *Chess) whiteKingMoves() []Move {
	kingIndex := bits.TrailingZeros64(chess.Boards[WhiteKing])

	// The king can only land on an empty square or capture a Black piece.
	kingMoves := KingAttack[kingIndex] & ^chess.whiteKingDangerZone() & ^chess.whites()
	return appendDestinationMoves(nil, WhiteKing, WhiteKing, kingIndex, kingMoves)
}

// enPassantMoves returns every legal en passant move. En passant is rare, so
// the move is applied and the resulting position is checked for self-check.
func (chess *Chess) enPassantMoves() []Move {
	// Enpassant target can only be on Rank 6 (Rank index 5)
	if chess.EnPassantTarget < 40 || 47 < chess.EnPassantTarget {
		return nil
	}

	// A White pawn must be on the file beside the en passant target.
	target := uint64(0x1) << chess.EnPassantTarget
	epSources := (target >> 9) & chess.Boards[WhitePawn] & ^FileMasks[0]
	epSources |= (target >> 7) & chess.Boards[WhitePawn] & ^FileMasks[7]

	// Records the current state for later rollback
	wpTemp, bpTemp := chess.Boards[WhitePawn], chess.Boards[BlackPawn]
	var moves []Move

	for epSources != 0 {
		sourceIndex := bits.TrailingZeros64(epSources)

		// Apply the en passant capture. We won't use MakeMove,
		// since that function also modified other states and perform
		// some unnecessary calculation not needed for this check
		clearBit(sourceIndex, &chess.Boards[WhitePawn])
		setBit(chess.EnPassantTarget, &chess.Boards[WhitePawn])
		clearBit(chess.EnPassantTarget-8, &chess.Boards[BlackPawn])

		if !chess.isWhiteKingChecked() {
			moves = append(moves, Move{
				FromBoard: WhitePawn,
				FromIndex: sourceIndex,
				ToBoard:   WhitePawn,
				ToIndex:   chess.EnPassantTarget,
			})
		}

		// Restore the board after checking the move.
		chess.Boards[WhitePawn] = wpTemp
		chess.Boards[BlackPawn] = bpTemp

		clearBit(sourceIndex, &epSources)
	}

	return moves
}

// pinSPMoves returns the moves of a sliding piece pinned along rayline: it may
// capture the attacker or move anywhere between the king and the attacker.
func pinSPMoves(movePiece, attackerIndex, pinPieceIndex int, rayline uint64) []Move {
	// Initialize the moves list, with the capture attacker in the list
	moves := []Move{{
		FromBoard: movePiece,
		FromIndex: pinPieceIndex,
		ToBoard:   movePiece,
		ToIndex:   attackerIndex,
	}}

	// We need to remove the piece on the rayline, since a move
	// with source index = dest index is invalid
	clearBit(pinPieceIndex, &rayline)
	for rayline != 0 {
		index := bits.TrailingZeros64(rayline)
		moves = append(moves, Move{
			FromBoard: movePiece,
			FromIndex: pinPieceIndex,
			ToBoard:   movePiece,
			ToIndex:   index,
		})
		clearBit(index, &rayline)
	}

	return moves
}

// pinPawnMovesInFile returns the moves of a White pawn pinned along a file.
// The pawn may advance one or two squares, but cannot capture.
func pinPawnMovesInFile(pinPieceIndex int, empty uint64) []Move {
	pawnMoves := (uint64(0x1) << (pinPieceIndex + 8)) & empty
	pawnMoves |= (uint64(0x1) << (pinPieceIndex + 16)) & empty & (empty << 8) & RankMasks[3]

	return appendDestinationMoves(nil, WhitePawn, WhitePawn, pinPieceIndex, pawnMoves)
}

// pinPawnMovesInDiagonal returns the capture move of a White pawn pinned
// along a diagonal or anti-diagonal. Such a pawn may only capture the pinner.
func pinPawnMovesInDiagonal(direction, pinPieceIndex, attackerIndex int) []Move {
	pinMove := (uint64(0x1) << (pinPieceIndex + direction)) & (uint64(0x1) << attackerIndex)
	if pinMove == 0 {
		return nil
	}

	return appendPawnMove(nil, pinPieceIndex, attackerIndex)
}

// appendPinMoves adds the moves available to a pinned White piece. Every
// pinned piece is removed from the temporary piece boards, even when it has no
// legal move along the pin line (for example a pinned knight).
// Note that, the reason why this method accept the pointer of bitboards instead of
// just directly modify chess.Boards, for no-check case, pinned pieces legal moves are
// sliding along the rayline (which we already calculated in this method), so to avoid
// duplicate in calculating pseudo-legal moves of others pieces, the bitboards need to be
// extracted to temporary boards and pinned piece need to be removed.
// Basically, this function job is to calculate the rayline, identify if the attacker is SP,
// pawn move in file or pawn capture, and call the corresponding function that do the actual
// jobs of generating moves and appending
func (chess *Chess) appendPinMoves(
	moves []Move,
	kingIndex, attackerIndex, direction int,
	wp, wr, wn, wb, wq *uint64,
) []Move {
	min, max := min(kingIndex, attackerIndex), max(kingIndex, attackerIndex)
	rayline := calculateRayAttackLine(min, max, direction)

	// A pin exists when there are no Black pieces and exactly one White piece
	// between the king and the attacker.
	whites, blacks := chess.whites(), chess.blacks()
	if bits.OnesCount64(rayline&blacks) != 0 || bits.OnesCount64(rayline&whites) != 1 {
		return moves
	}

	pinPieceIndex := bits.TrailingZeros64(rayline & whites)

	switch direction {
	case Rank, File:
		switch {
		case isPieceAtIndex(*wr, pinPieceIndex):
			moves = append(moves, pinSPMoves(WhiteRook, attackerIndex, pinPieceIndex, rayline)...)
		case isPieceAtIndex(*wq, pinPieceIndex):
			moves = append(moves, pinSPMoves(WhiteQueen, attackerIndex, pinPieceIndex, rayline)...)
		case direction == File && isPieceAtIndex(*wp, pinPieceIndex):
			moves = append(moves, pinPawnMovesInFile(pinPieceIndex, ^(whites|blacks))...)
		}
	case Diagonal, AntiDiagonal:
		switch {
		case isPieceAtIndex(*wb, pinPieceIndex):
			moves = append(moves, pinSPMoves(WhiteBishop, attackerIndex, pinPieceIndex, rayline)...)
		case isPieceAtIndex(*wq, pinPieceIndex):
			moves = append(moves, pinSPMoves(WhiteQueen, attackerIndex, pinPieceIndex, rayline)...)
		case isPieceAtIndex(*wp, pinPieceIndex):
			moves = append(moves, pinPawnMovesInDiagonal(direction, pinPieceIndex, attackerIndex)...)
		}
	}

	clearBitAcrossBoards(pinPieceIndex, wp, wr, wn, wb, wq)

	return moves
}

// pinMoves returns every move of White pieces pinned by a Black slider and
// removes those pieces from the temporary piece boards.
// Basically, this method identifies what are the attackers, and what are the
// attacker direction, then simply call appendPinMoves to calculate the actual moves
func (chess *Chess) pinMoves(kingIndex int, wp, wr, wn, wb, wq *uint64) []Move {
	var moves []Move

	// Pins along ranks and files come from rooks and queens.
	attackers := chess.Boards[BlackRook] | chess.Boards[BlackQueen]
	for attackers != 0 {
		attackerIndex := bits.TrailingZeros64(attackers)

		direction := 0
		switch {
		case isAtSameRank(kingIndex, attackerIndex):
			direction = Rank
		case isAtSameFile(kingIndex, attackerIndex):
			direction = File
		}

		if direction != 0 {
			moves = chess.appendPinMoves(moves, kingIndex, attackerIndex, direction, wp, wr, wn, wb, wq)
		}

		clearBit(attackerIndex, &attackers)
	}

	// Pins along diagonals come from bishops and queens.
	attackers = chess.Boards[BlackBishop] | chess.Boards[BlackQueen]
	for attackers != 0 {
		attackerIndex := bits.TrailingZeros64(attackers)

		direction := 0
		switch {
		case isAtSameDiagonal(kingIndex, attackerIndex):
			direction = Diagonal
		case isAtSameAntiDiagonal(kingIndex, attackerIndex):
			direction = AntiDiagonal
		}

		if direction != 0 {
			moves = chess.appendPinMoves(moves, kingIndex, attackerIndex, direction, wp, wr, wn, wb, wq)
		}

		clearBit(attackerIndex, &attackers)
	}

	return moves
}

// captureAttackerMoves returns every legal capture of the checking piece.
// Promotions are expanded into queen, rook, bishop and knight moves.
func (chess *Chess) captureAttackerMoves(wp, wr, wn, wb, wq uint64, attackerIndex int) []Move {
	var moves []Move

	// Pawn captures.
	pawnCaptures := pawnAttackersTo(wp, White, attackerIndex)
	moves = appendPawnCaptureMoves(moves, pawnCaptures, attackerIndex)

	// Rook captures.
	moves = appendSourceMoves(moves, WhiteRook, WhiteRook, attackerIndex,
		chess.attackersTo(WhiteRook, White, wr, attackerIndex))

	// Knight captures.
	moves = appendSourceMoves(moves, WhiteKnight, WhiteKnight, attackerIndex,
		chess.attackersTo(WhiteKnight, White, wn, attackerIndex))

	// Bishop captures.
	moves = appendSourceMoves(moves, WhiteBishop, WhiteBishop, attackerIndex,
		chess.attackersTo(WhiteBishop, White, wb, attackerIndex))

	// Queen captures.
	moves = appendSourceMoves(moves, WhiteQueen, WhiteQueen, attackerIndex,
		chess.attackersTo(WhiteQueen, White, wq, attackerIndex))

	return moves
}

// appendBlockPawnMoves adds the pawn moves that place a pawn on blockIndex.
func appendBlockPawnMoves(moves []Move, wp, empty uint64, blockIndex int) []Move {
	blockMoves := (uint64(0x1) << blockIndex) >> 8 & wp
	blockMoves |= (uint64(0x1) << blockIndex) >> 16 & (empty >> 8) & wp & RankMasks[1]

	return appendPawnCaptureMoves(moves, blockMoves, blockIndex)
}

// appendBlockMoves adds the rook, knight, bishop and queen moves that place a
// piece on blockIndex.
func (chess *Chess) appendBlockMoves(moves []Move, wr, wn, wb, wq uint64, blockIndex int) []Move {
	moves = appendSourceMoves(moves, WhiteRook, WhiteRook, blockIndex,
		chess.attackersTo(WhiteRook, White, wr, blockIndex))

	moves = appendSourceMoves(moves, WhiteKnight, WhiteKnight, blockIndex,
		chess.attackersTo(WhiteKnight, White, wn, blockIndex))

	moves = appendSourceMoves(moves, WhiteBishop, WhiteBishop, blockIndex,
		chess.attackersTo(WhiteBishop, White, wb, blockIndex))

	moves = appendSourceMoves(moves, WhiteQueen, WhiteQueen, blockIndex,
		chess.attackersTo(WhiteQueen, White, wq, blockIndex))

	return moves
}

// blockingAttackerMoves returns every legal move that puts a White piece
// between the White king and a checking sliding piece.
func (chess *Chess) blockingAttackerMoves(wp, wr, wn, wb, wq uint64, attackerIndex, kingIndex int) []Move {
	empty := ^(chess.whites() | chess.blacks())
	min, max := min(attackerIndex, kingIndex), max(attackerIndex, kingIndex)
	direction := 0

	switch {
	case isAtSameRank(attackerIndex, kingIndex):
		direction = Rank
	case isAtSameFile(attackerIndex, kingIndex):
		direction = File
	case isAtSameDiagonal(attackerIndex, kingIndex):
		direction = Diagonal
	case isAtSameAntiDiagonal(attackerIndex, kingIndex):
		direction = AntiDiagonal
	}

	var moves []Move

	// A pawn can only block a rank check by advancing from the square below.
	if direction == Rank {
		for index := min + Rank; index < max; index += Rank {
			moves = appendBlockPawnMoves(moves, wp, empty, index)
		}
	}

	for index := min + direction; index < max; index += direction {
		// On a diagonal a pawn can also advance from the square below.
		if direction == Diagonal || direction == AntiDiagonal {
			moves = appendBlockPawnMoves(moves, wp, empty, index)
		}

		moves = chess.appendBlockMoves(moves, wr, wn, wb, wq, index)
	}

	return moves
}

// pseudoLegalMoves returns all pseudo-legal moves of the given White pieces.
func (chess *Chess) pseudoLegalMoves(wp, wr, wn, wb, wq uint64) []Move {
	moves := chess.pawnPseudoLegalMoves(wp)

	// Sliding and jumping pieces may not land on a square occupied by White.
	allowed := ^chess.whites()
	moves = chess.appendPieceMoves(moves, WhiteRook, wr, allowed)
	moves = chess.appendPieceMoves(moves, WhiteKnight, wn, allowed)
	moves = chess.appendPieceMoves(moves, WhiteBishop, wb, allowed)
	moves = chess.appendPieceMoves(moves, WhiteQueen, wq, allowed)

	return moves
}

// pawnPseudoLegalMoves returns all pseudo-legal White pawn moves: pushes,
// double pushes and captures.
func (chess *Chess) pawnPseudoLegalMoves(wp uint64) []Move {
	blacks := chess.blacks()
	empty := ^(chess.whites() | blacks)
	var moves []Move

	// Single push.
	for destinations := (wp << 8) & empty; destinations != 0; {
		index := bits.TrailingZeros64(destinations)
		moves = appendPawnMove(moves, index-8, index)
		clearBit(index, &destinations)
	}

	// Double push.
	destinations := (wp << 16) & empty & (empty << 8) & RankMasks[3]
	for destinations != 0 {
		index := bits.TrailingZeros64(destinations)
		moves = appendPawnMove(moves, index-16, index)
		clearBit(index, &destinations)
	}

	// Capture to the right.
	destinations = (wp << 7) & blacks & ^FileMasks[0]
	for destinations != 0 {
		index := bits.TrailingZeros64(destinations)
		moves = appendPawnMove(moves, index-7, index)
		clearBit(index, &destinations)
	}

	// Capture to the left.
	destinations = (wp << 9) & blacks & ^FileMasks[7]
	for destinations != 0 {
		index := bits.TrailingZeros64(destinations)
		moves = appendPawnMove(moves, index-9, index)
		clearBit(index, &destinations)
	}

	return moves
}

// appendPieceMoves adds every move of the pieces in pieces, restricted to
// allowed destinations.
func (chess *Chess) appendPieceMoves(moves []Move, kind int, pieces, allowed uint64) []Move {
	for pieces != 0 {
		fromIndex := bits.TrailingZeros64(pieces)
		destinations := chess.rule(kind, White, fromIndex) & allowed
		moves = appendDestinationMoves(moves, kind, kind, fromIndex, destinations)
		clearBit(fromIndex, &pieces)
	}

	return moves
}

// whiteMoveGeneration returns every legal move for the side to move when that
// side is White.
func (chess *Chess) whiteMoveGeneration() []Move {
	// Temporary piece boards. Pinned pieces are removed from these boards as
	// they are found, because they may only move along their pin line.
	wp := chess.Boards[WhitePawn]
	wr := chess.Boards[WhiteRook]
	wn := chess.Boards[WhiteKnight]
	wb := chess.Boards[WhiteBishop]
	wq := chess.Boards[WhiteQueen]

	kingIndex := bits.TrailingZeros64(chess.Boards[WhiteKing])

	// Generate king moves first.
	moves := chess.whiteKingMoves()

	attackers, hasSlidingAttacker := chess.calculateWhiteKingAttackers()

	// In double check only the king can move. If White has no other piece,
	// there is nothing left to generate either.
	if bits.OnesCount64(attackers) > 1 || wp|wr|wn|wb|wq == 0 {
		return moves
	}

	moves = append(moves, chess.enPassantMoves()...)

	// Calculate pinned pieces and their legal moves.
	pinMoves := chess.pinMoves(kingIndex, &wp, &wr, &wn, &wb, &wq)

	// In single check, the check can only be resolved by capturing or blocking
	// the checking piece.
	if bits.OnesCount64(attackers) == 1 {
		attackerIndex := bits.TrailingZeros64(attackers)
		moves = append(moves, chess.captureAttackerMoves(wp, wr, wn, wb, wq, attackerIndex)...)

		if hasSlidingAttacker {
			moves = append(moves, chess.blockingAttackerMoves(wp, wr, wn, wb, wq, attackerIndex, kingIndex)...)
		}

		return moves
	}

	// No check: pseudo-legal moves are legal except for the pinned pieces,
	// whose moves were generated separately.
	moves = append(moves, chess.pseudoLegalMoves(wp, wr, wn, wb, wq)...)
	moves = append(moves, pinMoves...)

	// Castling is only available when the king and the relevant squares are
	// empty and not attacked.
	empty := ^(chess.whites() | chess.blacks())
	whiteKingInDanger := chess.whiteKingDangerZone()

	if chess.CastlingPrivilege&WhiteKingSide == WhiteKingSide &&
		empty&WhiteKingSideCastleEmptyMask == WhiteKingSideCastleEmptyMask &&
		whiteKingInDanger&WhiteKingSideCastleDangerMask == 0 {
		moves = append(moves, Move{Castling: WhiteKingSide})
	}

	if chess.CastlingPrivilege&WhiteQueenSide == WhiteQueenSide &&
		empty&WhiteQueenSideCastleEmptyMask == WhiteQueenSideCastleEmptyMask &&
		whiteKingInDanger&WhiteQueenSideCastleDangerMask == 0 {
		moves = append(moves, Move{Castling: WhiteQueenSide})
	}

	return moves
}

// MoveGeneration returns every legal move for the side to move. Black moves
// are generated by mirroring the position, generating White moves and mapping
// the result back.
func (chess *Chess) MoveGeneration() []Move {
	if chess.SideToMove != Black {
		return chess.whiteMoveGeneration()
	}

	// NOTE: flip here just mean that, you can apply White logic
	// on Black. The result need to flip as well to be correct
	// (since chess.Flip just flip the board state, not moves)
	chess.Flip()
	moves := chess.whiteMoveGeneration()
	chess.Flip()

	reflectedMoves := make([]Move, 0, len(moves))
	for _, move := range moves {
		switch move.Castling {
		case WhiteKingSide:
			move.Castling = BlackKingSide
		case WhiteQueenSide:
			move.Castling = BlackQueenSide
		default:
			move.FromBoard += 6
			move.ToBoard += 6
			move.FromIndex = flipIndexThroughHorizontalAxis(move.FromIndex)
			move.ToIndex = flipIndexThroughHorizontalAxis(move.ToIndex)
		}

		reflectedMoves = append(reflectedMoves, move)
	}

	return reflectedMoves
}
