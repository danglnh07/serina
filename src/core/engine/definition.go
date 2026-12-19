package engine

// BIT_MASK constant
var (
	// RANK constant (from RANK_1 to RANK_8)
	RankMasks = [8]uint64{
		0xFF, 0xFF00, 0xFF0000, 0xFF000000, 0xFF00000000, 0xFF0000000000, 0xFF000000000000, 0xFF00000000000000,
	}

	// FILE constant (from FILE_1 to FILE_8)
	FileMasks = [8]uint64{
		0x8080808080808080, 0x4040404040404040, 0x2020202020202020, 0x1010101010101010,
		0x808080808080808, 0x404040404040404, 0x202020202020202, 0x101010101010101,
	}

	// DIAGONAL constant (from DIAGONAL_1 to DIAGONAL_15) (DIAGONAL is the y = x line, from top-left to bottom-right)
	DiagonalMasks = [15]uint64{
		0x8000000000000000, 0x4080000000000000, 0x2040800000000000, 0x1020408000000000, 0x810204080000000,
		0x408102040800000, 0x204081020408000, 0x102040810204080, 0x1020408102040, 0x10204081020,
		0x102040810, 0x1020408, 0x10204, 0x102, 0x1,
	}

	// ANTI_DIAGONAL constant (from ANTI_DIAGONAL_1 to ANTI_DIAGONAL_15) (ANTI_DIAGONAL is the y = -x line, from top-right to bottom-left)
	AntiDiagonalMasks = [15]uint64{
		0x100000000000000, 0x201000000000000, 0x402010000000000, 0x804020100000000, 0x1008040201000000,
		0x2010080402010000, 0x4020100804020100, 0x8040201008040201, 0x80402010080402, 0x804020100804,
		0x8040201008, 0x80402010, 0x804020, 0x8040, 0x80,
	}

	// Knight attack bit pattern array. This pattern array map to the bitboard representation (bitboard has index 0 in the LSB)
	// For example, if we have a knight bitboard = 1, then it attack pattern is the first element (0x20400 in this case)
	KnightAttack = [64]uint64{
		0x20400, 0x50800, 0xA1100, 0x142200, 0x284400, 0x508800, 0xA01000, 0x402000,
		0x2040004, 0x5080008, 0xA110011, 0x14220022, 0x28440044, 0x50880088, 0xA0100010, 0x40200020,
		0x204000402, 0x508000805, 0xA1100110A, 0x1422002214, 0x2844004428, 0x5088008850, 0xA0100010A0, 0x4020002040,
		0x20400040200, 0x50800080500, 0xA1100110A00, 0x142200221400, 0x284400442800, 0x508800885000, 0xA0100010A000, 0x402000204000,
		0x2040004020000, 0x5080008050000, 0xA1100110A0000, 0x14220022140000, 0x28440044280000, 0x50880088500000, 0xA0100010A00000, 0x40200020400000,
		0x204000402000000, 0x508000805000000, 0xA1100110A000000, 0x1422002214000000, 0x2844004428000000, 0x5088008850000000, 0xA0100010A0000000, 0x4020002040000000,
		0x400040200000000, 0x800080500000000, 0x1100110A00000000, 0x2200221400000000, 0x4400442800000000, 0x8800885000000000, 0x100010A000000000, 0x2000204000000000,
		0x4020000000000, 0x8050000000000, 0x110A0000000000, 0x22140000000000, 0x44280000000000, 0x88500000000000, 0x10A00000000000, 0x20400000000000,
	}

	// King attack bit pattern array. This pattern array map to the bitboard representation (bitboard has index 0 in the LSB)
	// For example, if we have a king bitboard = 1, then it attack pattern is the first element (0x302 in this case)
	KingAttack = [64]uint64{
		0x302, 0x705, 0xE0A, 0x1C14, 0x3828, 0x7050, 0xE0A0, 0xC040,
		0x30203, 0x70507, 0xE0A0E, 0x1C141C, 0x382838, 0x705070, 0xE0A0E0, 0xC040C0,
		0x3020300, 0x7050700, 0xE0A0E00, 0x1C141C00, 0x38283800, 0x70507000, 0xE0A0E000, 0xC040C000,
		0x302030000, 0x705070000, 0xE0A0E0000, 0x1C141C0000, 0x3828380000, 0x7050700000, 0xE0A0E00000, 0xC040C00000,
		0x30203000000, 0x70507000000, 0xE0A0E000000, 0x1C141C000000, 0x382838000000, 0x705070000000, 0xE0A0E0000000, 0xC040C0000000,
		0x3020300000000, 0x7050700000000, 0xE0A0E00000000, 0x1C141C00000000, 0x38283800000000, 0x70507000000000, 0xE0A0E000000000, 0xC040C000000000,
		0x302030000000000, 0x705070000000000, 0xE0A0E0000000000, 0x1C141C0000000000, 0x3828380000000000, 0x7050700000000000, 0xE0A0E00000000000, 0xC040C00000000000,
		0x203000000000000, 0x507000000000000, 0xA0E000000000000, 0x141C000000000000, 0x2838000000000000, 0x5070000000000000, 0xA0E0000000000000, 0x40C0000000000000,
	}
)

const (
	// Rank constant. Its value is the number of bit you need to shift
	// to move 1 square along the Rank direction
	Rank = 1
	// File constant. Its value is the number of bit you need to shift
	// to move 1 square along the File direction
	File = 8
	// Diagonal constant. Its value is the number of bit you need to shift
	// to move 1 square along the Diagonal direction
	Diagonal = 7
	// Anti-diagonal constant. Its value is the number of bit you need to shift
	// to move 1 square along the Anti-diagonal direction
	AntiDiagonal = 9
)

const (
	// White side to move constant. Its value does not matter
	White = 8
	// Black side to move constant. Its value does not matter
	Black = 16
)

// Castling mask (KQkq) used 4 bits to represent (there are a total of 2^4 cases).

const (
	// White King side castling mask (1000)
	WhiteKingSide = 8
	// White Queen side castling mask (0100)
	WhiteQueenSide = 4
	// Black King side castling mask (0010)
	BlackKingSide = 2
	// Black Queen side castling mask (0001)
	BlackQueenSide = 1
)

// Piece value constants. Its value is the index of the Boards array

const (
	WhitePawn = iota
	WhiteRook
	WhiteKnight
	WhiteBishop
	WhiteQueen
	WhiteKing
	BlackPawn
	BlackRook
	BlackKnight
	BlackBishop
	BlackQueen
	BlackKing
)

// Castling related masks. These masks are used to check if a castling can be performed

var (
	WhiteKingSideCastleEmptyMask   = (FileMasks[5] | FileMasks[6]) & RankMasks[0]                // F1, G1
	WhiteQueenSideCastleEmptyMask  = (FileMasks[1] | FileMasks[2] | FileMasks[3]) & RankMasks[0] // B1, C1, D1
	WhiteKingSideCastleDangerMask  = (FileMasks[4] | FileMasks[5] | FileMasks[6]) & RankMasks[0] // E1, F1, G1
	WhiteQueenSideCastleDangerMask = (FileMasks[2] | FileMasks[3] | FileMasks[4]) & RankMasks[0] // C1, D1, E1
)

// pieceMapping map between a FEN notation of a chess piece with the constant piece value
var pieceMapping = map[rune]int{
	'P': WhitePawn,
	'R': WhiteRook,
	'N': WhiteKnight,
	'B': WhiteBishop,
	'Q': WhiteQueen,
	'K': WhiteKing,
	'p': BlackPawn,
	'r': BlackRook,
	'n': BlackKnight,
	'b': BlackBishop,
	'q': BlackQueen,
	'k': BlackKing,
}

// csMapping maps a castling move to the rook and king squares involved, plus
// the castling-privilege bitmask that survives the move.
var csMapping = map[int][5]int{
	WhiteKingSide:  {0, 2, 3, 1, 3},
	WhiteQueenSide: {7, 4, 3, 5, 3},
	BlackKingSide:  {56, 58, 59, 57, 12},
	BlackQueenSide: {63, 60, 59, 61, 12},
}

// MaximumDepthSupported is the maximum depth that the engine will allow
// for tree traversal
const MaximumDepthSupported = 30

// KeySize is the size of the keys array that holds the pseudo-random
// numbers used for transposition table. The number 802 is calculated by
//
// 12 x 64 piece-square pair + 2 side-to-move + 16 castling + 16 enpassant target + 1 halfmove
const KeySize = 803 + MaximumDepthSupported

var (
	// Material value of each piece type (centipawn)
	material = map[int]int{
		WhitePawn:   100,
		WhiteRook:   500,
		WhiteKnight: 320,
		WhiteBishop: 330,
		WhiteQueen:  900,
		WhiteKing:   20000,
	}

	// Piece-square value (https://www.chessprogramming.org/Simplified_Evaluation_Function)
	pieceSquareTable = [6][]int{
		WhitePawn: {
			0, 0, 0, 0, 0, 0, 0, 0,
			50, 50, 50, 50, 50, 50, 50, 50,
			10, 10, 20, 30, 30, 20, 10, 10,
			5, 5, 10, 25, 25, 10, 5, 5,
			0, 0, 0, 20, 20, 0, 0, 0,
			5, -5, -10, 0, 0, -10, -5, 5,
			5, 10, 10, -20, -20, 10, 10, 5,
			0, 0, 0, 0, 0, 0, 0, 0,
		},

		WhiteRook: {
			0, 0, 0, 0, 0, 0, 0, 0,
			5, 10, 10, 10, 10, 10, 10, 5,
			-5, 0, 0, 0, 0, 0, 0, -5,
			-5, 0, 0, 0, 0, 0, 0, -5,
			-5, 0, 0, 0, 0, 0, 0, -5,
			-5, 0, 0, 0, 0, 0, 0, -5,
			-5, 0, 0, 0, 0, 0, 0, -5,
			0, 0, 0, 5, 5, 0, 0, 0,
		},

		WhiteKnight: {
			-50, -40, -30, -30, -30, -30, -40, -50,
			-40, -20, 0, 0, 0, 0, -20, -40,
			-30, 0, 10, 15, 15, 10, 0, -30,
			-30, 5, 15, 20, 20, 15, 5, -30,
			-30, 0, 15, 20, 20, 15, 0, -30,
			-30, 5, 10, 15, 15, 10, 5, -30,
			-40, -20, 0, 5, 5, 0, -20, -40,
			-50, -40, -30, -30, -30, -30, -40, -50,
		},

		WhiteBishop: {
			-20, -10, -10, -10, -10, -10, -10, -20,
			-10, 0, 0, 0, 0, 0, 0, -10,
			-10, 0, 5, 10, 10, 5, 0, -10,
			-10, 5, 5, 10, 10, 5, 5, -10,
			-10, 0, 10, 10, 10, 10, 0, -10,
			-10, 10, 10, 10, 10, 10, 10, -10,
			-10, 5, 0, 0, 0, 0, 5, -10,
			-20, -10, -10, -10, -10, -10, -10, -20,
		},

		WhiteQueen: {
			-20, -10, -10, -5, -5, -10, -10, -20,
			-10, 0, 0, 0, 0, 0, 0, -10,
			-10, 0, 5, 5, 5, 5, 0, -10,
			-5, 0, 5, 5, 5, 5, 0, -5,
			0, 0, 5, 5, 5, 5, 0, -5,
			-10, 5, 5, 5, 5, 5, 0, -10,
			-10, 0, 5, 0, 0, 0, 0, -10,
			-20, -10, -10, -5, -5, -10, -10, -20,
		},

		WhiteKing: {
			-30, -40, -40, -50, -50, -40, -40, -30,
			-30, -40, -40, -50, -50, -40, -40, -30,
			-30, -40, -40, -50, -50, -40, -40, -30,
			-30, -40, -40, -50, -50, -40, -40, -30,
			-20, -30, -30, -40, -40, -30, -30, -20,
			-10, -20, -20, -20, -20, -20, -20, -10,
			20, 20, 0, 0, 0, 0, 20, 20,
			20, 30, 10, 0, 0, 10, 30, 20,
		},
	}
)

const (
	// Mate is the score of a checkmate at ply 0. Mate scores are adjusted by
	// the ply at which the mate occurs, so a mate found sooner is always
	// preferred. It is deliberately smaller than Infinity so that negating a
	// mate score and adding/subtracting a ply cannot overflow an int.
	Mate = 30_000

	// Infinity is larger than any evaluation or mate score. It is used as the
	// initial alpha-beta window. We don't use the actual max int value to avoid
	// any overflow issues.
	Infinity = 31_000

	// MateThreshold is the boundary between normal evaluations and mate
	// scores. Normal evaluations are material and piece-square values in
	// centipawns, so even a huge material advantage stays far below it. Mate
	// scores are Mate-distance or -Mate+distance, so every mate inside
	// MaximumDepthSupported lies above it:
	//
	//   normal evaluations  <  MateThreshold  <  Mate-MaximumDepthSupported  <=  Mate
	//   (e.g. +1_500)          (29_000)          (29_970 ... 30_000)            (30_000)
	//
	// The threshold lets the engine tell the two kinds of score apart without
	// knowing the search depth:
	//   - ttStorageScore/ttSearchScore add or subtract the ply only for mate
	//     scores, so a mate stored at one ply is still correct when the same
	//     position is reached at another ply.
	//   - The UCI layer reports "score mate" instead of "score cp".
	//
	// The 1_000 margin is much wider than any reachable mate distance, so a
	// real evaluation can never be mistaken for a mate score.
	MateThreshold = Mate - 1_000
)

const (
	// maxOrderPly bounds the per-ply buffers used for move ordering. It covers
	// the 64-ply depth limit of the UCI layer with one ply of headroom.
	maxOrderPly = 65

	// maxOrderMoves bounds the per-ply ordering buffer. 218 is the largest
	// number of legal moves in any chess position.
	maxOrderMoves = 220

	// Move ordering scores. They only affect the order in which moves are
	// searched, never which moves are searched or the final score. A beta
	// cutoff on an earlier move prunes more of the tree, so the categories
	// below are ordered by how likely a move is to be best.
	//
	// The gaps between categories are wide enough for the tie-break scores
	// inside a category to stay below the next category.
	orderTTMove       = 1_000_000
	orderPromotion    = 800_000 // plus 10 * promoted piece value
	orderCapture      = 600_000 // plus MVV-LVA
	orderKillerFirst  = 400_000
	orderKillerSecond = 399_000
	orderCastle       = 50_000
	orderHistoryMax   = 300_000 // history is capped below the killers
)
