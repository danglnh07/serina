package engine

import (
	"fmt"
	"strconv"
	"strings"
)

// Chess struct
type Chess struct {
	Boards            [12]uint64
	SideToMove        int
	EnPassantTarget   int // Range from 0 to 63
	CastlingPrivilege int // Use 4 bit integer to represent: KQkq (exactly in this order)
	Halfmove          int
	Fullmove          int
}

func NewChess() *Chess {
	return &Chess{
		Boards:            [12]uint64{}, // Empty boards
		SideToMove:        White,        // White turn as default
		EnPassantTarget:   -1,           // No en passant target
		CastlingPrivilege: 0,            // No castling privilege
		Halfmove:          0,            // Default halfmove
		Fullmove:          1,            // Default fullmove
	}
}

// Clear reset the state of Chess struct to default value
func (chess *Chess) Clear() {
	for i := WhitePawn; i <= BlackKing; i++ {
		chess.Boards[i] = 0
	}
	chess.EnPassantTarget = -1
	chess.CastlingPrivilege = 0
	chess.SideToMove = White
	chess.Halfmove = 0
	chess.Fullmove = 1
}

// FEN import a FEN notation string to the Chess struct
func (chess *Chess) FEN(fen string) (err error) {
	// Clear the old data of chess object (in case of replay)
	chess.Clear()

	// Split the fen string
	data := strings.Split(fen, " ")
	if len(data) < 4 {
		return fmt.Errorf("failed to parse FEN: expected at least 4 fields (fen = %s)", fen)
	}

	// Setup bitboards
	boardIndex := 63
	for _, piece := range data[0] {
		// A valid syntax FEN string can only have digit from 1 to 8
		if '1' <= piece && piece <= '8' {
			boardIndex -= int(piece - '0')
		} else if piece != '/' {
			p, ok := pieceMapping[piece]
			if !ok {
				return fmt.Errorf("failed to setup bitboard: invalid FEN (board = %s, piece = %c)", data[1], piece)
			}
			chess.Boards[p] |= 0x1 << boardIndex
			boardIndex--
		}
	}

	// Get the side to move
	switch data[1] {
	case "b":
		chess.SideToMove = Black
	case "w":
		chess.SideToMove = White
	default:
		return fmt.Errorf("failed to setup side to move: invalid FEN (stm = %s)", data[1])
	}

	// Calculate castling privilege
	if data[2] == "-" {
		chess.CastlingPrivilege = 0
	} else {
		for _, cs := range data[2] {
			switch cs {
			case 'K':
				chess.CastlingPrivilege |= WhiteKingSide
			case 'Q':
				chess.CastlingPrivilege |= WhiteQueenSide
			case 'k':
				chess.CastlingPrivilege |= BlackKingSide
			case 'q':
				chess.CastlingPrivilege |= BlackQueenSide
			default:
				return fmt.Errorf("failed to setup casting: invalid FEN (casting = %s)", data[2])
			}
		}
	}

	// Register en passant target
	if data[3] == "-" {
		chess.EnPassantTarget = -1
	} else {
		if len(data[3]) != 2 {
			return fmt.Errorf("failed to setup en passant target: invalid FEN (en passant = %s)", data[3])
		}
		chess.EnPassantTarget = toIndex(data[3])
		if !isValidIndex(chess.EnPassantTarget) {
			return fmt.Errorf("failed to setup en passant target: invalid FEN (en passant = %s)", data[3])
		}
	}

	// Set move counters with defaults
	chess.Halfmove = 0
	chess.Fullmove = 1

	if len(data) < 5 {
		return nil
	}

	halfmove, err := strconv.Atoi(data[4])
	if err != nil {
		return fmt.Errorf("failed to setup halfmove: invalid FEN (halfmove = %s, error = %w)", data[4], err)
	}
	chess.Halfmove = halfmove

	if len(data) < 6 {
		return nil
	}

	fullmove, err := strconv.Atoi(data[5])
	if err != nil {
		return fmt.Errorf("failed to setup fullmove: invalid FEN (fullmove = %s, error = %w)", data[5], err)
	}
	chess.Fullmove = fullmove

	return nil
}

// Clone returns a deep copy of the current position.
func (chess *Chess) Clone() *Chess {
	clone := NewChess()

	clone.Boards = chess.Boards
	clone.SideToMove = chess.SideToMove
	clone.EnPassantTarget = chess.EnPassantTarget
	clone.CastlingPrivilege = chess.CastlingPrivilege
	clone.Halfmove = chess.Halfmove
	clone.Fullmove = chess.Fullmove

	return clone
}

// Flip flips the whole chess struct through horizontal axis.
// It means that the all the boards, side to move, castling rights
// and en passant target are flipped,
func (chess *Chess) Flip() {
	// Flip bitboards
	for i := range 6 {
		chess.Boards[i], chess.Boards[i+6] = flipBoardThroughHorizontalAxis(chess.Boards[i+6]), flipBoardThroughHorizontalAxis(chess.Boards[i])
	}

	// Flip side to move.
	if chess.SideToMove == White {
		chess.SideToMove = Black
	} else {
		chess.SideToMove = White
	}

	// Flip en passant target
	if chess.EnPassantTarget != -1 {
		chess.EnPassantTarget = flipIndexThroughHorizontalAxis(chess.EnPassantTarget)
	}

	// Flip casting privilege.
	// Add '15' mask to make sure the value is only 4 bits
	chess.CastlingPrivilege = ((chess.CastlingPrivilege >> 2) | (chess.CastlingPrivilege << 2)) & 15

	// Halfmove and Fullmove shouldn't be affected
}

// IsChecked return true if the king of the current side to move is checked
func (chess *Chess) IsChecked() bool {
	if chess.SideToMove == White {
		return chess.isWhiteKingChecked()
	} else {
		return chess.isBlackKingChecked()
	}
}

// IsCheckmate return true true if the current side to move is checkmate
func (chess *Chess) IsCheckmate() bool {
	// The IsCheck call should be called first to avoid move generation
	return chess.IsChecked() && len(chess.MoveGeneration()) == 0
}

// IsStalemate return true if the current side to move is stalemate
func (chess *Chess) IsStalemate() bool {
	// The IsCheck call should be called first to avoid move generation
	return !chess.IsChecked() && len(chess.MoveGeneration()) == 0
}

// FiftyMoveRule return true if the 50-moves rule is true
func (chess *Chess) FiftyMoveRule() bool {
	return chess.Halfmove >= 100
}

// ThreeFoldRepetition checks if the current state leads to 3-folds repetition
// This assumes that the current state has already been included
// in the history
func (chess *Chess) ThreeFoldRepetition(history []int64, keys []int64) bool {
	if len(history) == 0 {
		return false
	}
	current := chess.hash(keys)
	count := 0

	// Since a half move can only increase when a capture happen, or pawn move; and
	// both these moves make the state irreversible (capture pieces cannot return to
	// a board, and pawn can only advance, not backward), so repetition can only
	// happen in the halfmove interval. Since repetition also count side to move,
	// we jump 2 steps in the history
	for i, back := len(history)-1, 0; i >= 0 && back <= chess.Halfmove; i, back = i-2, back+2 {
		if history[i] == current {
			count++
			if count >= 3 {
				return true
			}
		}
	}
	return false
}

// IsTerminal return true if game over (either side to move is win/lose/draw)
func (chess *Chess) IsTerminal(history []int64, keys []int64) bool {
	// Since terminal only return bool, check for no move is more efficient
	// than calling chess.IsCheckmate() || chess.IsStalemate() (which can result
	// in to 2 calls for move generation)
	if len(chess.MoveGeneration()) == 0 {
		return true
	}

	return chess.FiftyMoveRule() || chess.ThreeFoldRepetition(history, keys)
}
