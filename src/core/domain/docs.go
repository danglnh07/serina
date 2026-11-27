// Package engine contain the core code of serina chess engine
package engine

/*
 * Serina chess engine implementation:
 * 1. The LSB (left most bit, index 0) is square H1, MSB (right most bit, index 63) is square A8
 * 2. Diagonal lines are y = x lines, counted from top left to bottom right
 * 3. Anti-diagonal lines are y = -x lines, counted from top right to bottom left
 * 4. To convert between index to rank, file, diagonal and anti-diagonal:
 * 4.1. Rank = index DIV 8
 * 4.2. File = 7 - index MOD 8
 * 4.3. Diagonal = 14 - (index DIV 8 + index MOD 8)
 * Any square that stay in the same index has the same value of (index DIV 8 + index MOD 8),
 * and since the first diagonal (line that go through A8) is line 0,
 * and (index DIV 8 + index MOD 8) = 14, thus we have such formula
 * 4.4. Anti-diagonal = 7 - (index DIV 8 - index MOD 8)
 * Same case as diagonal, any square stay in the same anti-diagonal has the same
 * (index DIV 8 - index MOD 8), and the first anti-diagonal (go through H8) has
 * (index DIV 8 - index MOD 8) = 7, thus the above formula
 * 5. Hyperbola Quintessence: used for calculate ray attack, which is useful for calculating
 * sliding pieces move (rook, bishop, queen). Its essence is based on this formula:
 * lineAttacks = (o-2r) ^ reverse(o'-2r'), where:
 * o = occupation bitboard
 * r = the bitboard representation of the current index that we want to calculate,
 * basically r = 0x1 << index
 * o' and r' is the notation for reversed bit
 * When calculating the actual ray, we need to apply the mask of the direction to the formula,
 * since this is just for horizontal line. So, the actual formula is:
 * lineAttacks = (o & mask - 2r) ^ reverse(o'-2r'), where mask is the directional mask, basically
 * the mask of the rank/file/diagonal/anti-diagonal of the index that we are calculating.
 * Refer to: https://www.chessprogramming.org/Hyperbola_Quintessence for more information
 * 6. Move direction:
 * Up: << 8
 * Down: >> 8
 * Left: << 1
 * Right: >> 1
 * Top left: << 9
 * Top right: << 7
 * Bottom left: >> 7
 * Bottom right: >> 9
 * 7. Special rule about moves:
 * 7.1. Pawn:
 * - En passant can only capture pawn
 * - If pawn moves to the left, its destination can never be in File A
 * - If pawn moves to the right, its destination can never be in File H
 * 8. Chess is symmetric, which means that, using a result of one color and flip them through the
 * horizontal axis will result to the result of the other side => Just need to write logic for
 * a single side (White)
 * 9. There are 3 cases in chess:
 * - The king is checked by more than 1 attacker (1)
 * - The king is checked by exactly 1 attacker (2)
 * - The king is safe (3)
 * For each case, the legal moves are:
 * - Case (1): only King can move
 * - Case (2): there are 3 ways to solve this:
 *   - King escape or capture the enemy (which is the same as case (1))
 *   - Capture the attacker using other pieces.
 *   - Blocking the attack line of attacker. This is only possible if the attacker is SP (sliding pieces)
 * - Case (3): any pseudo legal moves that didn't expose the King to danger are legal.
 * One thing to note that: for pinned pieces (piece that is currently block the attack line of attacker),
 * they CAN only move along the attack line (except for Knight), they cannot capture or blocking
 * En passant is quite tricky to calculate, and since it's rare to happen, we can just use the make move - rollback
 * strategy to determine the legality of en passant moves, so it wouldn't matter which case the current board is
 *
 */
