package serina

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"serina/src/core/engine"
)

const (
	// engineName and engineAuthor are reported by the UCI handshake.
	engineName   = "Serina"
	engineAuthor = "danglnh07"

	// startFEN is the standard initial position.
	startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

	// defaultHashMB is the default size of the search transposition table.
	defaultHashMB = 64

	// searchEntrySize is an approximation of engine.Node's size in bytes. It is
	// only used to turn a requested hash size in megabytes into a power of two
	// number of entries.
	searchEntrySize = 72

	// maxSearchDepth is the deepest iteration attempted by the UCI layer.
	maxSearchDepth = 64

	// defaultMoveOverhead is reserved from the clock for communication and
	// scheduling.
	defaultMoveOverhead = 30 * time.Millisecond
)

// RunUCI speaks the Universal Chess Interface on r and w until the GUI sends
// "quit" or r reaches EOF.
func RunUCI(r io.Reader, w io.Writer) {
	uci := newUCIEngine(w)
	uci.run(r)
}

// uciEngine is the state of one UCI session. The current position lives in
// serina, while a search works on clones so that the event loop can keep
// answering commands such as "stop" and "isready".
type uciEngine struct {
	serina *Serina
	tt     engine.TranspositionTable[engine.Node]
	ttBits int

	out   io.Writer
	outMu sync.Mutex

	stop     atomic.Bool
	searchWG sync.WaitGroup

	moveOverhead time.Duration
}

func newUCIEngine(out io.Writer) *uciEngine {
	serina, err := NewSerina(startFEN)
	if err != nil {
		// startFEN is a compile-time constant, so this can only happen if the
		// engine's FEN parser regresses.
		panic(fmt.Sprintf("invalid start FEN: %v", err))
	}

	ttBits := hashBitsFromMB(defaultHashMB)
	return &uciEngine{
		serina:       serina,
		tt:           engine.NewSearchTranspositionTable(ttBits),
		ttBits:       ttBits,
		out:          out,
		moveOverhead: defaultMoveOverhead,
	}
}

// run reads commands until quit or EOF.
func (e *uciEngine) run(r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !e.handle(line) {
			break
		}

		if err := scanner.Err(); err != nil {
			panic(fmt.Sprintf("unexpected error when reading commands: %v", err))
		}
	}

	e.stopSearch()
}

// handle processes one command. It returns false when the engine should exit.
func (e *uciEngine) handle(line string) bool {
	tokens := strings.Fields(line)

	switch tokens[0] {
	case "uci":
		e.handleUCI()
	case "isready":
		e.writeLine("readyok")
	case "setoption":
		e.handleSetOption(tokens)
	case "ucinewgame":
		e.stopSearch()
		e.reset()
	case "position":
		e.handlePosition(tokens)
	case "go":
		e.handleGo(tokens)
	case "stop":
		// The search goroutine notices the flag and prints bestmove itself.
		e.stop.Store(true)
	case "ponderhit":
		// Pondering is not supported. If a search is running, it will finish
		// normally.
	case "quit":
		e.stopSearch()
		return false
	case "d", "board":
		e.printBoard()
	default:
		// Unknown commands are ignored, as required by UCI.
	}

	return true
}

func (e *uciEngine) handleUCI() {
	e.writeLine("id name " + engineName)
	e.writeLine("id author " + engineAuthor)
	e.writeLine(fmt.Sprintf("option name Hash type spin default %d min 1 max 1024", defaultHashMB))
	e.writeLine(fmt.Sprintf("option name Move Overhead type spin default %d min 0 max 1000", defaultMoveOverhead.Milliseconds()))
	e.writeLine("uciok")
}

func (e *uciEngine) handleSetOption(tokens []string) {
	name, value := parseOption(tokens)

	switch strings.ToLower(name) {
	case "hash":
		mb, err := strconv.Atoi(value)
		if err != nil || mb <= 0 {
			return
		}
		e.stopSearch()
		e.ttBits = hashBitsFromMB(mb)
		e.tt = engine.NewSearchTranspositionTable(e.ttBits)
	case "move overhead":
		ms, err := strconv.Atoi(value)
		if err != nil || ms < 0 {
			return
		}
		e.stopSearch()
		e.moveOverhead = time.Duration(ms) * time.Millisecond
	}
}

// parseOption extracts the name and value of a setoption command. Both names
// and values may contain spaces.
func parseOption(tokens []string) (name, value string) {
	nameIndex, valueIndex := -1, len(tokens)

	for i := 1; i < len(tokens); i++ {
		switch tokens[i] {
		case "name":
			nameIndex = i
		case "value":
			valueIndex = i
		}
	}

	if nameIndex < 0 {
		return "", ""
	}
	if valueIndex >= len(tokens) || valueIndex <= nameIndex {
		return strings.Join(tokens[nameIndex+1:], " "), ""
	}
	return strings.Join(tokens[nameIndex+1:valueIndex], " "), strings.Join(tokens[valueIndex+1:], " ")
}

// reset starts a new game: the standard initial position, an empty history,
// and a fresh transposition table.
func (e *uciEngine) reset() {
	serina, err := NewSerina(startFEN)
	if err != nil {
		return
	}
	e.serina = serina
	e.tt = engine.NewSearchTranspositionTable(e.ttBits)
}

// handlePosition applies a "position" command. Moves are matched against the
// legal move list, so both castling (e1g1) and promotions (e7e8q) are handled
// correctly.
func (e *uciEngine) handlePosition(tokens []string) {
	e.stopSearch()

	args := tokens[1:]
	var fen string
	movesIndex := 0

	switch {
	case len(args) > 0 && args[0] == "startpos":
		fen = startFEN
		movesIndex = 1
	case len(args) > 0 && args[0] == "fen":
		end := 1
		for end < len(args) && args[end] != "moves" {
			end++
		}
		if end == 1 {
			return
		}
		fen = strings.Join(args[1:end], " ")
		movesIndex = end
	default:
		return
	}

	chess := engine.NewChess()
	if err := chess.FEN(fen); err != nil {
		return
	}

	e.serina.Chess = chess
	e.serina.History = e.serina.History[:0]

	if movesIndex < len(args) && args[movesIndex] == "moves" {
		for _, notation := range args[movesIndex+1:] {
			move, ok := findLegalMove(chess, notation)
			if !ok {
				break
			}
			// History holds the positions before the current one. Record the
			// hash before applying the move.
			e.serina.History = append(e.serina.History, chess.StateHash(e.serina.Keys))
			chess.MakeMove(move)
		}
	}
}

// goLimits is the subset of the "go" parameters the engine understands.
type goLimits struct {
	depth     int
	movetime  time.Duration
	wtime     time.Duration
	btime     time.Duration
	winc      time.Duration
	binc      time.Duration
	movestogo int
	infinite  bool
}

func (e *uciEngine) handleGo(tokens []string) {
	e.startSearch(parseGoLimits(tokens))
}

func parseGoLimits(tokens []string) goLimits {
	var limits goLimits

	for i := 1; i < len(tokens); i++ {
		switch tokens[i] {
		case "depth":
			if i+1 < len(tokens) {
				limits.depth, _ = strconv.Atoi(tokens[i+1])
				i++
			}
		case "movetime":
			if i+1 < len(tokens) {
				limits.movetime = parseDurationMS(tokens[i+1])
				i++
			}
		case "wtime":
			if i+1 < len(tokens) {
				limits.wtime = parseDurationMS(tokens[i+1])
				i++
			}
		case "btime":
			if i+1 < len(tokens) {
				limits.btime = parseDurationMS(tokens[i+1])
				i++
			}
		case "winc":
			if i+1 < len(tokens) {
				limits.winc = parseDurationMS(tokens[i+1])
				i++
			}
		case "binc":
			if i+1 < len(tokens) {
				limits.binc = parseDurationMS(tokens[i+1])
				i++
			}
		case "movestogo":
			if i+1 < len(tokens) {
				limits.movestogo, _ = strconv.Atoi(tokens[i+1])
				i++
			}
		case "infinite":
			limits.infinite = true
		}
	}

	return limits
}

func parseDurationMS(value string) time.Duration {
	ms, err := strconv.Atoi(value)
	if err != nil || ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

// startSearch stops any previous search and starts a new one on a clone of the
// current position.
func (e *uciEngine) startSearch(limits goLimits) {
	e.stopSearch()
	e.stop.Store(false)

	chess := e.serina.Chess.Clone()
	history := append([]int64(nil), e.serina.History...)
	keys := e.serina.Keys
	tt := e.tt

	e.searchWG.Go(func() {
		e.search(chess, history, keys, tt, limits)
	})
}

// stopSearch asks the running search to stop and waits for it to finish.
func (e *uciEngine) stopSearch() {
	e.stop.Store(true)
	e.searchWG.Wait()
	e.stop.Store(false)
}

// search runs iterative deepening and prints the final best move. An iteration
// that is interrupted is discarded; the best move from the last completed
// iteration is kept.
func (e *uciEngine) search(
	chess *engine.Chess,
	history []int64,
	keys []int64,
	tt engine.TranspositionTable[engine.Node],
	limits goLimits,
) {
	start := time.Now()

	var deadline time.Time
	if budget := e.timeBudget(limits, chess.SideToMove); budget > 0 {
		deadline = start.Add(budget)
	}

	maxDepth := limits.depth
	if maxDepth <= 0 || maxDepth > maxSearchDepth {
		maxDepth = maxSearchDepth
	}

	stop := func() bool {
		if e.stop.Load() {
			return true
		}
		return !deadline.IsZero() && time.Now().After(deadline)
	}

	var (
		bestMove       engine.Move
		completedDepth int
		totalNodes     int64
	)

	for depth := 1; depth <= maxDepth; depth++ {
		if stop() {
			break
		}

		result := chess.SearchWithOptions(depth, history, keys, tt, engine.SearchOptions{Stop: stop})
		totalNodes += result.Nodes

		if !result.Completed {
			break
		}
		if result.Move == (engine.Move{}) {
			// The root position is terminal.
			break
		}

		bestMove = result.Move
		completedDepth = depth
		e.writeInfo(depth, result.Score, totalNodes, time.Since(start), result.Move)

		// A forced mate has been proven. Searching deeper cannot change the
		// game result, so stop and keep the remaining clock.
		if result.Score >= engine.MateThreshold || result.Score <= -engine.MateThreshold {
			break
		}
	}

	// If the very first iteration was interrupted, at least return a legal
	// move instead of leaving the GUI waiting.
	if bestMove == (engine.Move{}) && completedDepth == 0 {
		if moves := chess.MoveGeneration(); len(moves) > 0 {
			bestMove = moves[0]
		}
	}

	if bestMove == (engine.Move{}) {
		e.writeLine("bestmove 0000")
		return
	}
	e.writeLine("bestmove " + uciMoveString(bestMove))
}

// timeBudget returns how long the current move may take. A zero duration means
// no time limit (search until stopped or until maxSearchDepth).
func (e *uciEngine) timeBudget(limits goLimits, sideToMove int) time.Duration {
	if limits.infinite {
		return 0
	}

	if limits.movetime > 0 {
		budget := max(limits.movetime-e.moveOverhead, time.Millisecond)
		return budget
	}

	var remaining, increment time.Duration
	if sideToMove == engine.White {
		remaining, increment = limits.wtime, limits.winc
	} else {
		remaining, increment = limits.btime, limits.binc
	}
	if remaining <= 0 {
		return 0
	}

	movesToGo := limits.movestogo
	if movesToGo <= 0 {
		movesToGo = 30
	}

	budget := remaining/time.Duration(movesToGo) + increment/2
	budget -= e.moveOverhead
	if budget < time.Millisecond {
		budget = time.Millisecond
	}

	// Never spend the whole remaining clock in one move.
	if maximum := remaining - e.moveOverhead; maximum > 0 && budget > maximum {
		budget = maximum
	}

	return budget
}

func (e *uciEngine) writeInfo(depth, score int, nodes int64, elapsed time.Duration, move engine.Move) {
	elapsedMS := max(elapsed.Milliseconds(), 1)
	nps := nodes * 1000 / elapsedMS

	e.writeLine(fmt.Sprintf(
		"info depth %d score %s nodes %d nps %d time %d pv %s",
		depth, formatScore(score), nodes, nps, elapsedMS, uciMoveString(move),
	))
}

// formatScore converts an engine score to the UCI cp/mate form.
func formatScore(score int) string {
	switch {
	case score >= engine.MateThreshold:
		return fmt.Sprintf("mate %d", (engine.Mate-score+1)/2)
	case score <= -engine.MateThreshold:
		return fmt.Sprintf("mate -%d", (engine.Mate+score+1)/2)
	default:
		return fmt.Sprintf("cp %d", score)
	}
}

// uciMoveString converts a move to the UCI long algebraic notation. Castling
// is sent as the king's from/to squares, not as O-O.
func uciMoveString(move engine.Move) string {
	switch move.Castling {
	case engine.WhiteKingSide:
		return "e1g1"
	case engine.WhiteQueenSide:
		return "e1c1"
	case engine.BlackKingSide:
		return "e8g8"
	case engine.BlackQueenSide:
		return "e8c8"
	}
	return move.String()
}

// findLegalMove matches a UCI move string against the legal moves of the
// current position.
func findLegalMove(chess *engine.Chess, notation string) (engine.Move, bool) {
	notation = strings.ToLower(strings.TrimSpace(notation))
	for _, move := range chess.MoveGeneration() {
		if uciMoveString(move) == notation {
			return move, true
		}
	}
	return engine.Move{}, false
}

// hashBitsFromMB converts a requested table size in megabytes to a power of two
// number of entries.
func hashBitsFromMB(mb int) int {
	if mb < 1 {
		mb = 1
	}

	entries := int64(mb) * 1024 * 1024 / searchEntrySize
	bits := 12
	for bits < 24 && entries >= int64(1)<<(bits+1) {
		bits++
	}
	return bits
}

func (e *uciEngine) writeLine(line string) {
	e.outMu.Lock()
	defer e.outMu.Unlock()
	_, err := fmt.Fprintln(e.out, line)
	if err != nil {
		panic(fmt.Sprintf("unexpected failure to print line: %v", err))
	}
}

// printBoard prints the current position for manual debugging.
func (e *uciEngine) printBoard() {
	pieces := [12]rune{'P', 'R', 'N', 'B', 'Q', 'K', 'p', 'r', 'n', 'b', 'q', 'k'}

	var b strings.Builder
	for rank := 7; rank >= 0; rank-- {
		fmt.Fprintf(&b, "%d ", rank+1)
		for file := 7; file >= 0; file-- {
			index := rank*8 + file
			piece := '.'
			for kind := engine.WhitePawn; kind <= engine.BlackKing; kind++ {
				if e.serina.Chess.Boards[kind]&(uint64(1)<<index) != 0 {
					piece = pieces[kind]
					break
				}
			}
			b.WriteRune(piece)
			b.WriteRune(' ')
		}
		b.WriteRune('\n')
	}
	b.WriteString("  a b c d e f g h\n")

	side := "white"
	if e.serina.Chess.SideToMove == engine.Black {
		side = "black"
	}
	fmt.Fprintf(&b, "side to move: %s, halfmove: %d, fullmove: %d\n",
		side, e.serina.Chess.Halfmove, e.serina.Chess.Fullmove)

	e.writeLine(strings.TrimRight(b.String(), "\n"))
}
