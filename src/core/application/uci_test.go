package serina

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"serina/src/core/engine"
)

func newUCITestChess(t *testing.T, fen string) *engine.Chess {
	t.Helper()

	chess := engine.NewChess()
	if err := chess.FEN(fen); err != nil {
		t.Fatalf("FEN(%q) failed: %v", fen, err)
	}
	return chess
}

func TestUCIMoveString(t *testing.T) {
	start := newUCITestChess(t, startFEN)
	pawnMove := engine.NewMove(start, "e2e4")

	promotion := newUCITestChess(t, "4k3/P7/8/8/8/8/8/4K3 w - - 0 1")
	queenPromotion := engine.NewMove(promotion, "a7a8q")

	tests := []struct {
		name string
		move engine.Move
		want string
	}{
		{"WhiteKingSide", engine.Move{Castling: engine.WhiteKingSide}, "e1g1"},
		{"WhiteQueenSide", engine.Move{Castling: engine.WhiteQueenSide}, "e1c1"},
		{"BlackKingSide", engine.Move{Castling: engine.BlackKingSide}, "e8g8"},
		{"BlackQueenSide", engine.Move{Castling: engine.BlackQueenSide}, "e8c8"},
		{"Normal", pawnMove, "e2e4"},
		{"Promotion", queenPromotion, "a7a8q"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := uciMoveString(tt.move); got != tt.want {
				t.Errorf("uciMoveString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFindLegalMove(t *testing.T) {
	tests := []struct {
		name     string
		fen      string
		notation string
		wantOK   bool
		wantMove engine.Move
	}{
		{
			name:     "PawnPush",
			fen:      startFEN,
			notation: "e2e4",
			wantOK:   true,
		},
		{
			name:     "KnightMove",
			fen:      startFEN,
			notation: "g1f3",
			wantOK:   true,
		},
		{
			name:     "UppercaseInput",
			fen:      startFEN,
			notation: "E2E4",
			wantOK:   true,
		},
		{
			name:     "IllegalPawnPush",
			fen:      startFEN,
			notation: "e2e5",
			wantOK:   false,
		},
		{
			name:     "WhiteKingSideCastling",
			fen:      "4k3/8/8/8/8/8/8/4K2R w K - 0 1",
			notation: "e1g1",
			wantOK:   true,
			wantMove: engine.Move{Castling: engine.WhiteKingSide},
		},
		{
			name:     "WhiteQueenSideCastling",
			fen:      "4k3/8/8/8/8/8/8/R3K3 w Q - 0 1",
			notation: "e1c1",
			wantOK:   true,
			wantMove: engine.Move{Castling: engine.WhiteQueenSide},
		},
		{
			name:     "BlackKingSideCastling",
			fen:      "r3k2r/8/8/8/8/8/8/4K3 b kq - 0 1",
			notation: "e8g8",
			wantOK:   true,
			wantMove: engine.Move{Castling: engine.BlackKingSide},
		},
		{
			name:     "QueenPromotion",
			fen:      "4k3/P7/8/8/8/8/8/4K3 w - - 0 1",
			notation: "a7a8q",
			wantOK:   true,
		},
		{
			name:     "KnightPromotion",
			fen:      "4k3/P7/8/8/8/8/8/4K3 w - - 0 1",
			notation: "a7a8n",
			wantOK:   true,
		},
		{
			name:     "IllegalPromotion",
			fen:      "4k3/P7/8/8/8/8/8/4K3 w - - 0 1",
			notation: "a7a8rq",
			wantOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chess := newUCITestChess(t, tt.fen)
			move, ok := findLegalMove(chess, tt.notation)

			if ok != tt.wantOK {
				t.Fatalf("findLegalMove(%q) ok = %v, want %v", tt.notation, ok, tt.wantOK)
			}
			if !tt.wantOK {
				return
			}
			if tt.wantMove != (engine.Move{}) && move != tt.wantMove {
				t.Errorf("findLegalMove(%q) = %+v, want %+v", tt.notation, move, tt.wantMove)
			}
			if got := uciMoveString(move); got != strings.ToLower(tt.notation) {
				t.Errorf("findLegalMove(%q) produced %q", tt.notation, got)
			}
		})
	}
}

func TestParseGoLimits(t *testing.T) {
	tests := []struct {
		name   string
		tokens []string
		want   goLimits
	}{
		{
			name:   "Depth",
			tokens: strings.Fields("go depth 5"),
			want:   goLimits{depth: 5},
		},
		{
			name:   "MoveTime",
			tokens: strings.Fields("go movetime 1500"),
			want:   goLimits{movetime: 1500 * time.Millisecond},
		},
		{
			name:   "Clock",
			tokens: strings.Fields("go wtime 3000 btime 2000 winc 100 binc 50 movestogo 20"),
			want: goLimits{
				wtime:     3000 * time.Millisecond,
				btime:     2000 * time.Millisecond,
				winc:      100 * time.Millisecond,
				binc:      50 * time.Millisecond,
				movestogo: 20,
			},
		},
		{
			name:   "Infinite",
			tokens: strings.Fields("go infinite"),
			want:   goLimits{infinite: true},
		},
		{
			name:   "MissingValue",
			tokens: strings.Fields("go depth"),
			want:   goLimits{},
		},
		{
			name:   "InvalidValue",
			tokens: strings.Fields("go movetime nope"),
			want:   goLimits{},
		},
		{
			name:   "SearchMovesIgnored",
			tokens: strings.Fields("go searchmoves e2e4 d2d4 depth 3"),
			want:   goLimits{depth: 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseGoLimits(tt.tokens); got != tt.want {
				t.Errorf("parseGoLimits(%v) = %+v, want %+v", tt.tokens, got, tt.want)
			}
		})
	}
}

func TestFormatScore(t *testing.T) {
	tests := []struct {
		name  string
		score int
		want  string
	}{
		{"MateInOne", engine.Mate - 1, "mate 1"},
		{"MateInOneBothPlies", engine.Mate - 2, "mate 1"},
		{"MateInTwo", engine.Mate - 3, "mate 2"},
		{"MatedInOne", -engine.Mate + 1, "mate -1"},
		{"MatedInTwo", -engine.Mate + 3, "mate -2"},
		{"CentipawnsPositive", 150, "cp 150"},
		{"CentipawnsNegative", -150, "cp -150"},
		{"Equal", 0, "cp 0"},
		{"MateThreshold", engine.MateThreshold, "mate 500"},
		{"BelowMateThreshold", engine.MateThreshold - 1, "cp 28999"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatScore(tt.score); got != tt.want {
				t.Errorf("formatScore(%d) = %q, want %q", tt.score, got, tt.want)
			}
		})
	}
}

func TestHashBitsFromMB(t *testing.T) {
	tests := []struct {
		mb       int
		wantBits int
	}{
		{0, 13},
		{1, 13},
		{64, 19},
		{1024, 23},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%dMB", tt.mb), func(t *testing.T) {
			got := hashBitsFromMB(tt.mb)
			if got != tt.wantBits {
				t.Errorf("hashBitsFromMB(%d) = %d, want %d", tt.mb, got, tt.wantBits)
			}

			requested := int64(max(tt.mb, 1)) * 1024 * 1024
			allocated := int64(1) << got * searchEntrySize
			if allocated > requested {
				t.Errorf("hashBitsFromMB(%d) allocates %d bytes, more than %d", tt.mb, allocated, requested)
			}
		})
	}
}

func TestTimeBudget(t *testing.T) {
	uci := &uciEngine{moveOverhead: 30 * time.Millisecond}

	tests := []struct {
		name       string
		limits     goLimits
		sideToMove int
		want       time.Duration
	}{
		{
			name:   "Infinite",
			limits: goLimits{infinite: true},
			want:   0,
		},
		{
			name:   "MoveTime",
			limits: goLimits{movetime: time.Second},
			want:   970 * time.Millisecond,
		},
		{
			name:   "MoveTimeShorterThanOverhead",
			limits: goLimits{movetime: 10 * time.Millisecond},
			want:   time.Millisecond,
		},
		{
			name:       "WhiteClock",
			limits:     goLimits{wtime: 3 * time.Second, btime: 10 * time.Second, winc: 100 * time.Millisecond, binc: 500 * time.Millisecond},
			sideToMove: engine.White,
			want:       120 * time.Millisecond,
		},
		{
			name:       "BlackClock",
			limits:     goLimits{wtime: 10 * time.Second, btime: 3 * time.Second, winc: 500 * time.Millisecond, binc: 100 * time.Millisecond},
			sideToMove: engine.Black,
			want:       120 * time.Millisecond,
		},
		{
			name:       "ClampedToRemaining",
			limits:     goLimits{wtime: 100 * time.Millisecond, movestogo: 10, winc: 500 * time.Millisecond},
			sideToMove: engine.White,
			want:       70 * time.Millisecond,
		},
		{
			name:       "NoClock",
			limits:     goLimits{},
			sideToMove: engine.White,
			want:       0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := uci.timeBudget(tt.limits, tt.sideToMove); got != tt.want {
				t.Errorf("timeBudget(%+v, %d) = %v, want %v", tt.limits, tt.sideToMove, got, tt.want)
			}
		})
	}
}

func TestParseOption(t *testing.T) {
	tests := []struct {
		name      string
		tokens    []string
		wantName  string
		wantValue string
	}{
		{"Hash", strings.Fields("setoption name Hash value 32"), "Hash", "32"},
		{"MoveOverhead", strings.Fields("setoption name Move Overhead value 50"), "Move Overhead", "50"},
		{"MissingValue", strings.Fields("setoption name Hash"), "Hash", ""},
		{"MissingName", strings.Fields("setoption value 32"), "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, value := parseOption(tt.tokens)
			if name != tt.wantName || value != tt.wantValue {
				t.Errorf("parseOption(%v) = (%q, %q), want (%q, %q)", tt.tokens, name, value, tt.wantName, tt.wantValue)
			}
		})
	}
}

func TestUCILoopHandshake(t *testing.T) {
	var out bytes.Buffer
	RunUCI(strings.NewReader("uci\nisready\nquit\n"), &out)

	got := out.String()
	for _, want := range []string{
		"id name " + engineName,
		"id author " + engineAuthor,
		"option name Hash",
		"option name Move Overhead",
		"uciok",
		"readyok",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("UCI output does not contain %q:\n%s", want, got)
		}
	}
}

func TestUCILoopPositionAndSearch(t *testing.T) {
	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()

	done := make(chan struct{})
	go func() {
		RunUCI(inReader, outWriter)
		_ = outWriter.Close()
		close(done)
	}()

	defer func() {
		_ = inWriter.Close()
		_ = outReader.Close()
		<-done
	}()

	// io.Pipe is unbuffered, so the commands must be written from a separate
	// goroutine while this test consumes the engine output.
	go func() {
		_, _ = fmt.Fprintln(inWriter, "uci")
		_, _ = fmt.Fprintln(inWriter, "isready")
		_, _ = fmt.Fprintln(inWriter, "position startpos moves e2e4 e7e5")
		_, _ = fmt.Fprintln(inWriter, "go depth 2")
	}()

	bestmove := waitForBestmove(t, outReader)
	if bestmove == "0000" {
		t.Fatal("engine returned no move")
	}

	chess := newUCITestChess(t, "rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2")
	if _, ok := findLegalMove(chess, bestmove); !ok {
		t.Errorf("bestmove %q is not legal in the searched position", bestmove)
	}

	_, _ = fmt.Fprintln(inWriter, "quit")
}

func waitForBestmove(t *testing.T, r io.Reader) string {
	t.Helper()

	lines := make(chan string, 1024)
	go func() {
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			lines <- scanner.Text()
			if err := scanner.Err(); err != nil {
				panic(fmt.Sprintf("unexpected failure when scanning: %v", err))
			}
		}
		close(lines)
	}()

	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()

	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatal("engine output closed before bestmove")
			}
			if after, ok0 := strings.CutPrefix(line, "bestmove "); ok0 {
				return strings.TrimSpace(after)
			}
		case <-timer.C:
			t.Fatal("timed out waiting for bestmove")
		}
	}
}
