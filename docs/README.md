# Serina engine implementation

The implementation of Serina chess engine use chess programming wiki as
a great reference: <https://chessprogramming.org/>, but not all the techniques/definitions
used in this project follow them

## Definitions and logic

1. The engine use bitboard implementation, where the LSB (left most bit, index 0)
   is square H1, MSB (right most bit, index 63) is square A8 (different than the
   little endian or big endian)
2. We use 0-based index for rank, file, diagonal and anti-diagonal. For example,
   rank index 3 is rank 4, file index 2 is file C
3. Diagonal lines are y = x lines, counted from top left to bottom right
4. Anti-diagonal lines are y = -x lines, counted from top right to bottom left
   ![Serina chessboard structure]("/./images/chessboard-structure.png")
5. To convert between square index (0 to 63) to rank, file, diagonal and anti-diagonal:
   - Rank = index DIV 8
   - File = 7 - (index MOD 8)
   - Diagonal = 14 - (index DIV 8 + index MOD 8)
   - Anti-diagonal: 7 - (index DIV 8 - index MOD 8)
6. Hyperbola Quintessence: used for calculate ray attack for sliding pieces (SPs)
   (rooks, bishops, queens). The formula is:

   $rayline = (o AND mask - 2\*r) XOR (o' - 2\*r')'$

   o = occupation bitboard \
   r = 0x1 << square index \
   o' = reverse(o) \
   r' = reverse(r) \
   mask = directional bitmask

7. Attack bitboard is bitboard that masks all the destination that piece(s) can
   attack to. Except for pawn (that has different rule for attack and moving,
   special move like enpassant), all attack bitboard = move bitboard
8. Move bitboard is bitboard that masks all the destination that piece(s) can
   move to
9. When mentioning direction, we use White player perspective
10. Movement: you can apply bit operation to move pieces of in a bitboard:
    - Up n square: bitboard << (n \* 8)
    - Down n square: bitboard >> (n \* 8)
    - Left n square: bitboard << n
    - Right n square: bitboard >> n
    - Top left n square: bitboard << (n \* 9)
    - Top right n square: bitboard >> (n \* 9)
    - Bottom left n square: bitboard << (n \* 7)
    - Bottom right n square: bitboard >> (n \* 7)

    Of course, if only works if you still move inside the board (for example,
    piece at index 63 (A8) cannot go left or up anymore, applying bit operation
    here would result in incorrect)

11. Because of bitboard move operation and pawn rules, you may notice that:
    - If pawn moves to the left, its current location can never be in File A
    - If pawn moves to the right, its current location can never be in File H
12. Chess is symmetric, so if you have all the White logic, flip the board
    through horizontal axis, and apply White logic code, you get Black result:

    ```go
    // White side

    flip()
    result := is_white_king_checked() // This would be Black King checked status
    flip()
    ```

    This technique would be used in this project to avoid code duplication,
    though performance-wise, this is slower because of the 2 times flipping cost

13. There are 3 cases in chess:
    1. The king is checked by more than 1 attacker (multi-check)
    2. The king is checked by exactly 1 attacker (single-check)
    3. The king is safe

    For each case, the legal moves are:
    - Case 1: only King can move (evasion)
    - Case 2: there are further 3 cases:
      - King escape or capture attacker (King moves)
      - If the attacker is a SP, then use one of your piece to shield your king
      - Capture the attacker
    - Case 3: any pseudo-legal moves that didn't expose the King to danger

    One thing to note that, there is a special case of pinned pieces
    (which basically is the result of using strategy 2 on case 2). A pinned piece
    can only move along the attacker's attack line (except for Knight since it cannot
    move straight). Moving out of the attack line would expose King to danger
    (strategy 3, case 3). Because of that nature, **pinned pieces cannot be used
    for blocking or capturing** (strategy 1 and 2, case 2)

14. It's quite tricky to calculate whether an enpassant is legal or not, and
    since it's really rare for enpassant to happen, we can just use the
    move - check - undo strategy. Again, this is not good, performance-wise, but
    it's acceptable

## Testing

The engine speaks UCI, so any match runner can drive it. The repository ships
two convenience scripts built on `cutechess-cli` and Stockfish:

```bash
make elo          # gauntlet vs Stockfish at 1320/1600/1900, 200 games each
make elo-quick    # same, 30 rounds per opponent (fast sanity check)
make sprt BASE=/path/to/baseline-binary
```

`make elo` plays one two-engine match per anchor, writes the PGN to
`results/gauntlet-<timestamp>.pgn`, and prints an Elo estimate anchored to
Stockfish's `UCI_Elo`. Override the defaults from the command line:

```bash
make elo ROUNDS=200 TC=10+0.1 ANCHORS="1600 1900 2200"
```

Requirements: `cutechess-cli` (or `cutechess-cli.AppImage` in the repository
root; the scripts add the `cli` argument automatically) and Stockfish
(`sudo apt install stockfish`). `scripts/elo.sh` and `scripts/sprt.sh` can also
be run directly; their environment variables are documented at the top of each
file, and the opening book is `scripts/openings.epd`.

A saturated score (0% or 100% against every anchor) makes the report print a
bound such as `below 1320 elo` instead of a fake number. Stockfish's `UCI_Elo`
cannot go below 1320, so a weaker engine needs a longer time control (or a
different opponent pool) before a number can be estimated.

## Web UI

The engine also serves a small web UI built with Go templates, HTMX and
Bootstrap 5. Start it with:

```bash
make web          # builds ./serina and runs ./serina web
# or
./serina web
```

The server listens on `http://localhost:8000` and provides three pages from the
shared navbar:

- `/perft` — render a FEN and run `FastPerft` with a divide table.
- `/play` — play White or Black against the engine. Games are persisted in
  `localStorage`; use the clear-local-storage button to reset.
- `/development` — convert between a `uint64` and highlighted squares, toggle
  bits, shift in each direction and flip the board horizontally.

Each page has a template/HTMX endpoint and a JSON API endpoint:

| Feature     | JSON API                                                                   | Template / HTMX                                                     |
| ----------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| Perft       | `POST /api/v1/perft`                                                       | `POST /perft/board`, `POST /perft/run`                              |
| Play        | `POST /api/v1/play/new`, `/move`, `/player-move`, `/engine-move`, `/state` | `POST /play/new`, `/move`, `/player-move`, `/engine-move`, `/state` |
| Development | `POST /api/v1/development`                                                 | `POST /development/board`                                           |

The browser play UI applies the player's move immediately through
`/play/player-move`, shows the engine thinking state, then requests
`/play/engine-move` and slides the moved piece into place. The combined
`/play/move` and `/api/v1/play/move` endpoints remain available.

Each play game can set `engineTimeMs` (engine search budget per move,
`50`–`10000` ms, default `700`) and `maxDepth` (`1`–`30`, default `8`) when the
game starts. The settings are returned in play responses as `data-engine-time-ms`
and `data-max-depth`, persisted in `localStorage` with the game, and sent on
subsequent requests. Requests that omit them use the defaults.
