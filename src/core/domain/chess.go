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

	// Setup bitboards
	boardIndex := 63
	for _, piece := range data[0] {
		// A valid syntax FEN string can only have digit from 1 to 8
		if '1' <= piece && piece <= '8' {
			boardIndex -= int(piece - '0')
		} else if piece != '/' {
			p, ok := PieceMapping[piece]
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
		chess.EnPassantTarget, err = ToIndex(data[3])
		if err != nil {
			return fmt.Errorf("failed to setup en passant target: %w", err)
		}
	}

	// Set move counters with defaults
	chess.Halfmove = 0
	chess.Fullmove = 1

	if len(data) <= 4 {
		return nil
	}

	halfmove, err := strconv.Atoi(data[4])
	if err != nil {
		return fmt.Errorf("failed to setup halfmove: invalid FEN (halfmove = %s, error = %w)", data[4], err)
	}
	chess.Halfmove = halfmove

	fullmove, err := strconv.Atoi(data[5])
	if err != nil {
		return fmt.Errorf("failed to setup fullmove: invalid FEN (halfmove = %s, error = %w)", data[5], err)
	}
	chess.Fullmove = fullmove

	return nil
}

func (chess *Chess) Flip() error {
	// Flip bitboards
	for i := WhitePawn; i <= BlackKing; i++ {
		chess.Boards[i] = FlipBoardThroughHorizontalAxis(chess.Boards[i])
	}

	// Flip side to move.
	switch chess.SideToMove {
	case White:
		chess.SideToMove = Black
	case Black:
		chess.SideToMove = White
	default:
		return fmt.Errorf("unexpected value for side to move: %d", chess.SideToMove)
	}

	// Flip en passant targer
	if chess.EnPassantTarget != -1 {
		var err error
		chess.EnPassantTarget, err = FlipIndexThroughHorizontalAxis(chess.EnPassantTarget)
		if err != nil {
			return fmt.Errorf("failed to flip en passant target (index = %d, error = %w)", chess.EnPassantTarget, err)
		}
	}

	// Flip casting privilege.
	// Add '15' mask to make sure the value is only 4 bits
	chess.CastlingPrivilege = ((chess.CastlingPrivilege >> 2) | (chess.CastlingPrivilege << 2)) & 15

	// Halfmove and Fullmove shouldn't be affected
	return nil
}
