package engine_test

import (
	"testing"

	engine "serina/src/core/domain"
)

func TestChess_Clear(t *testing.T) {
	tests := []struct {
		name string // description of this test case
	}{
		{
			"Chess.Clear_Success",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := engine.NewChess()
			chess.Clear()

			// Check for all value
			for i := engine.WhitePawn; i <= engine.BlackKing; i++ {
				if chess.Boards[i] != 0 {
					t.Errorf("Chess.Clear() failed: board %d is not 0 (got %d instead)", i, chess.Boards[i])
				}
			}

			if chess.EnPassantTarget != -1 {
				t.Errorf("Chess.Clear() failed: EnPassantTarget is not -1 (got %d instead)", chess.EnPassantTarget)
			}

			if chess.CastlingPrivilege != 0 {
				t.Errorf("Chess.Clear() failed: CastlingPrivilege is not 0 (got %d instead)", chess.CastlingPrivilege)
			}

			if chess.SideToMove != engine.White {
				t.Errorf("Chess.Clear() failed: SideToMove is not %d (got %d instead)", engine.White, chess.SideToMove)
			}

			if chess.Halfmove != 0 {
				t.Errorf("Chess.Clear() failed: Halfmove is not 0 (got %d instead)", chess.Halfmove)
			}

			if chess.Fullmove != 1 {
				t.Errorf("Chess.Clear() failed: Fullmove is not 1 (got %d instead)", chess.Fullmove)
			}
		})
	}
}

func TestChess_FEN(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		fen     string
		want    engine.Chess
		wantErr bool
	}{
		{
			"FEN_Success",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			engine.Chess{
				Boards: [12]uint64{
					engine.RankMasks[1],
					engine.RankMasks[0] & (engine.FileMasks[0] | engine.FileMasks[7]),
					engine.RankMasks[0] & (engine.FileMasks[1] | engine.FileMasks[6]),
					engine.RankMasks[0] & (engine.FileMasks[2] | engine.FileMasks[5]),
					engine.RankMasks[0] & engine.FileMasks[3],
					engine.RankMasks[0] & engine.FileMasks[4],
					engine.RankMasks[6],
					engine.RankMasks[7] & (engine.FileMasks[0] | engine.FileMasks[7]),
					engine.RankMasks[7] & (engine.FileMasks[1] | engine.FileMasks[6]),
					engine.RankMasks[7] & (engine.FileMasks[2] | engine.FileMasks[5]),
					engine.RankMasks[7] & engine.FileMasks[3],
					engine.RankMasks[7] & engine.FileMasks[4],
				},
				SideToMove:        engine.White,
				CastlingPrivilege: engine.WhiteKingSide | engine.WhiteQueenSide | engine.BlackKingSide | engine.BlackQueenSide,
				EnPassantTarget:   -1,
				Halfmove:          0,
				Fullmove:          1,
			},
			false,
		},
		{
			"FEN_Kiwipete_Success",
			"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq -",
			engine.Chess{
				Boards: [12]uint64{
					uint64(0x1<<8 + 0x1<<9 + 0x1<<10 + 0x1<<13 + 0x1<<14 + 0x1<<15 + 0x1<<27 + 0x1<<36),
					engine.RankMasks[0] & (engine.FileMasks[0] | engine.FileMasks[7]),
					uint64(0x1<<21 + 0x1<<35),
					uint64(0x1<<11 + 0x1<<12),
					uint64(0x1 << 18),
					engine.RankMasks[0] & engine.FileMasks[4],
					uint64(0x1<<16 + 0x1<<41 + 0x1<<50 + 0x1<<43 + 0x1<<52 + 0x1<<53 + 0x1<<30 + 0x1<<55),
					engine.RankMasks[7] & (engine.FileMasks[0] | engine.FileMasks[7]),
					uint64(0x1<<46 + 0x1<<42),
					uint64(0x1<<47 + 0x1<<49),
					uint64(0x1 << 51),
					engine.RankMasks[7] & engine.FileMasks[4],
				},
				SideToMove:        engine.White,
				CastlingPrivilege: engine.WhiteKingSide | engine.WhiteQueenSide | engine.BlackKingSide | engine.BlackQueenSide,
				EnPassantTarget:   -1,
				Halfmove:          0,
				Fullmove:          1,
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := engine.NewChess()
			gotErr := chess.FEN(tt.fen)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("FEN() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("FEN() succeeded unexpectedly")
			}

			// Check if the construction is correct
			for i := engine.WhitePawn; i <= engine.BlackKing; i++ {
				if chess.Boards[i] != tt.want.Boards[i] {
					t.Logf("FEN() bitboard mapping result: index: %d; expected: %d; got: %d", i, tt.want.Boards[i], chess.Boards[i])
					t.Errorf("FEN() failed: bitboard mismatched")
				}
			}

			if chess.SideToMove != tt.want.SideToMove {
				t.Logf("FEN() side to move mapping result: expected: %d; got: %d", tt.want.SideToMove, chess.SideToMove)
				t.Errorf("FEN() failed: side to move mismatched")
			}

			if chess.CastlingPrivilege != tt.want.CastlingPrivilege {
				t.Logf("FEN() castling mapping result: expected: %d; got: %d", tt.want.CastlingPrivilege, chess.CastlingPrivilege)
				t.Errorf("FEN() failed: castling mismatched")
			}

			if chess.EnPassantTarget != tt.want.EnPassantTarget {
				t.Logf("FEN() enpassant mapping result: expected: %d; got: %d", tt.want.EnPassantTarget, chess.EnPassantTarget)
				t.Errorf("FEN() failed: enpassant mismatched")
			}

			if chess.Halfmove != tt.want.Halfmove {
				t.Logf("FEN() halfmove mapping result: expected: %d; got: %d", tt.want.Halfmove, chess.Halfmove)
				t.Errorf("FEN() failed: halfmove mismatched")
			}

			if chess.Fullmove != tt.want.Fullmove {
				t.Logf("FEN() fullmove mapping result: expected: %d; got: %d", tt.want.Fullmove, chess.Fullmove)
				t.Errorf("FEN() failed: fullmove mismatched")
			}
		})
	}
}

func TestChess_Flip(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		fen     string
		want    engine.Chess
		wantErr bool
	}{
		{
			"Flip_Success",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			engine.Chess{
				Boards: [12]uint64{
					engine.RankMasks[6],
					engine.RankMasks[7] & (engine.FileMasks[0] | engine.FileMasks[7]),
					engine.RankMasks[7] & (engine.FileMasks[1] | engine.FileMasks[6]),
					engine.RankMasks[7] & (engine.FileMasks[2] | engine.FileMasks[5]),
					engine.RankMasks[7] & engine.FileMasks[3],
					engine.RankMasks[7] & engine.FileMasks[4],
					engine.RankMasks[1],
					engine.RankMasks[0] & (engine.FileMasks[0] | engine.FileMasks[7]),
					engine.RankMasks[0] & (engine.FileMasks[1] | engine.FileMasks[6]),
					engine.RankMasks[0] & (engine.FileMasks[2] | engine.FileMasks[5]),
					engine.RankMasks[0] & engine.FileMasks[3],
					engine.RankMasks[0] & engine.FileMasks[4],
				},
				SideToMove:        engine.Black,
				CastlingPrivilege: engine.WhiteKingSide | engine.WhiteQueenSide | engine.BlackKingSide | engine.BlackQueenSide,
				EnPassantTarget:   -1,
				Halfmove:          0,
				Fullmove:          1,
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := engine.NewChess()
			if err := chess.FEN(tt.fen); err != nil {
				t.Fatalf("failed to construct chess: invalid FEN (error = %v)", err)
			}
			gotErr := chess.Flip()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Flip() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Flip() succeeded unexpectedly")
			}

			// Check if the construction is correct
			for i := engine.WhitePawn; i <= engine.BlackKing; i++ {
				if chess.Boards[i] != tt.want.Boards[i] {
					t.Logf("Flip() bitboard mapping result: index: %d; expected: %d; got: %d", i, tt.want.Boards[i], chess.Boards[i])
					t.Errorf("Flip() failed: bitboard mismatched")
				}
			}

			if chess.SideToMove != tt.want.SideToMove {
				t.Logf("Flip() side to move mapping result: expected: %d; got: %d", tt.want.SideToMove, chess.SideToMove)
				t.Errorf("Flip() failed: side to move mismatched")
			}

			if chess.CastlingPrivilege != tt.want.CastlingPrivilege {
				t.Logf("Flip() castling mapping result: expected: %d; got: %d", tt.want.CastlingPrivilege, chess.CastlingPrivilege)
				t.Errorf("Flip() failed: castling mismatched")
			}

			if chess.EnPassantTarget != tt.want.EnPassantTarget {
				t.Logf("Flip() enpassant mapping result: expected: %d; got: %d", tt.want.EnPassantTarget, chess.EnPassantTarget)
				t.Errorf("Flip() failed: enpassant mismatched")
			}

			if chess.Halfmove != tt.want.Halfmove {
				t.Logf("Flip() halfmove mapping result: expected: %d; got: %d", tt.want.Halfmove, chess.Halfmove)
				t.Errorf("Flip() failed: halfmove mismatched")
			}

			if chess.Fullmove != tt.want.Fullmove {
				t.Logf("Flip() fullmove mapping result: expected: %d; got: %d", tt.want.Fullmove, chess.Fullmove)
				t.Errorf("Flip() failed: fullmove mismatched")
			}
		})
	}
}
