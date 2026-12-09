package engine

import (
	"fmt"
	"sync"
)

// Move describe information needed for making move
type Move struct {
	Castling  int
	FromBoard int
	FromIndex int
	ToBoard   int
	ToIndex   int
}

// String returns the move in coordinate notation. Promotions are suffixed with
// the lowercase piece letter and castling uses the usual O-O notation.
func (move Move) String() string {
	switch move.Castling {
	case WhiteKingSide:
		return "O-O"
	case WhiteQueenSide:
		return "O-O-O"
	case BlackKingSide:
		return "o-o"
	case BlackQueenSide:
		return "o-o-o"
	}

	str := fmt.Sprintf("%s%s", toAlgebraic(move.FromIndex), toAlgebraic(move.ToIndex))
	if move.ToBoard != move.FromBoard {
		switch move.ToBoard {
		case WhiteRook, BlackRook:
			str += "r"
		case WhiteKnight, BlackKnight:
			str += "n"
		case WhiteBishop, BlackBishop:
			str += "b"
		case WhiteQueen, BlackQueen:
			str += "q"
		}
	}

	return str
}

// NewMove parses a move in coordinate notation for the given position.
func NewMove(chess *Chess, str string) Move {
	switch str {
	case "O-O":
		return Move{Castling: WhiteKingSide}
	case "O-O-O":
		return Move{Castling: WhiteQueenSide}
	case "o-o":
		return Move{Castling: BlackKingSide}
	case "o-o-o":
		return Move{Castling: BlackQueenSide}
	}

	move := Move{
		FromIndex: toIndex(str[:2]),
		ToIndex:   toIndex(str[2:4]),
	}

	switch {
	case isPieceAtIndex(chess.Boards[WhitePawn], move.FromIndex):
		move.FromBoard = WhitePawn
		if len(str) == 5 {
			switch str[4] {
			case 'R', 'r':
				move.ToBoard = WhiteRook
			case 'N', 'n':
				move.ToBoard = WhiteKnight
			case 'B', 'b':
				move.ToBoard = WhiteBishop
			case 'Q', 'q':
				move.ToBoard = WhiteQueen
			}
		} else {
			move.ToBoard = WhitePawn
		}
	case isPieceAtIndex(chess.Boards[BlackPawn], move.FromIndex):
		move.FromBoard = BlackPawn
		if len(str) == 5 {
			switch str[4] {
			case 'R', 'r':
				move.ToBoard = BlackRook
			case 'N', 'n':
				move.ToBoard = BlackKnight
			case 'B', 'b':
				move.ToBoard = BlackBishop
			case 'Q', 'q':
				move.ToBoard = BlackQueen
			}
		} else {
			move.ToBoard = BlackPawn
		}
	case isPieceAtIndex(chess.Boards[WhiteRook], move.FromIndex):
		move.FromBoard, move.ToBoard = WhiteRook, WhiteRook
	case isPieceAtIndex(chess.Boards[WhiteKnight], move.FromIndex):
		move.FromBoard, move.ToBoard = WhiteKnight, WhiteKnight
	case isPieceAtIndex(chess.Boards[WhiteBishop], move.FromIndex):
		move.FromBoard, move.ToBoard = WhiteBishop, WhiteBishop
	case isPieceAtIndex(chess.Boards[WhiteQueen], move.FromIndex):
		move.FromBoard, move.ToBoard = WhiteQueen, WhiteQueen
	case isPieceAtIndex(chess.Boards[WhiteKing], move.FromIndex):
		move.FromBoard, move.ToBoard = WhiteKing, WhiteKing
	case isPieceAtIndex(chess.Boards[BlackRook], move.FromIndex):
		move.FromBoard, move.ToBoard = BlackRook, BlackRook
	case isPieceAtIndex(chess.Boards[BlackKnight], move.FromIndex):
		move.FromBoard, move.ToBoard = BlackKnight, BlackKnight
	case isPieceAtIndex(chess.Boards[BlackBishop], move.FromIndex):
		move.FromBoard, move.ToBoard = BlackBishop, BlackBishop
	case isPieceAtIndex(chess.Boards[BlackQueen], move.FromIndex):
		move.FromBoard, move.ToBoard = BlackQueen, BlackQueen
	case isPieceAtIndex(chess.Boards[BlackKing], move.FromIndex):
		move.FromBoard, move.ToBoard = BlackKing, BlackKing
	}

	return move
}

// Castling performs a castling move and updates the game state.
func (chess *Chess) Castling(cs int) {
	chess.EnPassantTarget = -1
	chess.Halfmove++

	if cs == WhiteKingSide || cs == WhiteQueenSide {
		clearBit(csMapping[cs][0], &chess.Boards[WhiteRook])
		setBit(csMapping[cs][1], &chess.Boards[WhiteRook])
		clearBit(csMapping[cs][2], &chess.Boards[WhiteKing])
		setBit(csMapping[cs][3], &chess.Boards[WhiteKing])
	} else {
		clearBit(csMapping[cs][0], &chess.Boards[BlackRook])
		setBit(csMapping[cs][1], &chess.Boards[BlackRook])
		clearBit(csMapping[cs][2], &chess.Boards[BlackKing])
		setBit(csMapping[cs][3], &chess.Boards[BlackKing])

		// Only a Black move increments the fullmove counter.
		chess.Fullmove++
	}

	chess.SideToMove = White + Black - chess.SideToMove
	chess.CastlingPrivilege &= csMapping[cs][4]
}

// MakeMove applies a move. The move is assumed to be legal and to belong to
// the side to move.
func (chess *Chess) MakeMove(move Move) {
	if move.Castling != 0 {
		chess.Castling(move.Castling)
		return
	}

	// Check if there is any capture for calculating halfmove
	hasCapture := isPieceAtIndex(chess.whites()|chess.blacks(), move.ToIndex)

	// Move the piece and place it on its destination.
	clearBit(move.FromIndex, &chess.Boards[move.FromBoard])
	setBit(move.ToIndex, &chess.Boards[move.ToBoard])

	// Calculate the capture square and remove the captured piece.
	captureIndex := move.ToIndex
	if chess.SideToMove == White {
		if move.FromBoard == WhitePawn && move.ToIndex == chess.EnPassantTarget {
			captureIndex = chess.EnPassantTarget - 8
			clearBit(captureIndex, &chess.Boards[BlackPawn])
		} else {
			// A king cannot be captured, so it is skipped here.
			for i := BlackPawn; i < BlackKing; i++ {
				clearBit(captureIndex, &chess.Boards[i])
			}
		}
	} else {
		if move.FromBoard == BlackPawn && move.ToIndex == chess.EnPassantTarget {
			captureIndex = chess.EnPassantTarget + 8
			clearBit(captureIndex, &chess.Boards[WhitePawn])
		} else {
			for i := WhitePawn; i < WhiteKing; i++ {
				clearBit(captureIndex, &chess.Boards[i])
			}
		}
	}

	// Recalculate the en passant target.
	if (move.FromBoard == WhitePawn || move.FromBoard == BlackPawn) && abs(move.ToIndex-move.FromIndex) == 16 {
		chess.EnPassantTarget = (move.ToIndex + move.FromIndex) / 2
	} else {
		chess.EnPassantTarget = -1
	}

	// Recalculate castling privileges.
	if !isPieceAtIndex(chess.Boards[WhiteKing], 3) {
		chess.CastlingPrivilege &= (BlackKingSide | BlackQueenSide)
	} else {
		// Lost white king side
		if !isPieceAtIndex(chess.Boards[WhiteRook], 0) {
			chess.CastlingPrivilege &= (WhiteQueenSide | BlackKingSide | BlackQueenSide)
		}

		// Lost white queen side
		if !isPieceAtIndex(chess.Boards[WhiteRook], 7) {
			chess.CastlingPrivilege &= (WhiteKingSide | BlackKingSide | BlackQueenSide)
		}
	}

	if !isPieceAtIndex(chess.Boards[BlackKing], 59) {
		chess.CastlingPrivilege &= (WhiteKingSide | WhiteQueenSide)
	} else {
		// Lost black king side
		if !isPieceAtIndex(chess.Boards[BlackRook], 56) {
			chess.CastlingPrivilege &= (WhiteKingSide | WhiteQueenSide | BlackQueenSide)
		}

		// Lost black queen side
		if !isPieceAtIndex(chess.Boards[BlackRook], 63) {
			chess.CastlingPrivilege &= (WhiteKingSide | WhiteQueenSide | BlackKingSide)
		}
	}

	if move.FromBoard == WhitePawn || move.FromBoard == BlackPawn || hasCapture {
		chess.Halfmove = 0
	} else {
		chess.Halfmove++
	}

	if chess.SideToMove == Black {
		chess.Fullmove++
	}

	chess.SideToMove = White + Black - chess.SideToMove
}

// Perft counts the leaf nodes of the legal move tree to the given depth. It
// uses position cloning rather than make/unmake and is single threaded.
func (chess *Chess) Perft(depth int, tt *TranspositionTable) int {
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
	key := chess.generateTableKey(depth)
	if val, ok := tt.Probe(key); ok {
		return val.count
	}

	// If miss, traverse to deeper depth
	count := 0
	for _, move := range chess.MoveGeneration() {
		clone := chess.Clone()
		clone.MakeMove(move)
		count += clone.Perft(depth-1, tt)
	}

	// Store result in transposition table
	tt.Store(entry{key: key, count: count})

	return count
}

// DividePerft returns the perft result split by root move, together with the
// total node count.
func (chess *Chess) DividePerft(depth int) (map[string]int, int) {
	if depth <= 0 {
		return nil, 1
	}

	results := make(map[string]int)
	total := 0

	for _, move := range chess.MoveGeneration() {
		clone := chess.Clone()
		clone.MakeMove(move)
		count := clone.Perft(depth-1, NewTranspositionTable(20))
		total += count
		results[move.String()] = count
	}

	return results, total
}

// FastPerft returns the divide perft result using one goroutine per root move
// when the tree is large enough to justify it.
func (chess *Chess) FastPerft(depth int) (map[string]int, int) {
	if depth <= 3 {
		return chess.DividePerft(depth)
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

			tt := NewTranspositionTable(19)
			clone := chess.Clone()
			clone.MakeMove(move)
			count := clone.Perft(depth-1, tt)

			mutex.Lock()
			result[move.String()] = count
			total += count
			mutex.Unlock()
		}(move)
	}

	wg.Wait()

	return result, total
}
