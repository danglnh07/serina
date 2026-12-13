package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	serina "serina/src/core/application"
)

// stdin is shared so that readFen and readDepth do not lose buffered input.
var stdin = bufio.NewReader(os.Stdin)

func readFen() string {
	fmt.Print("Enter FEN: ")
	fen, err := stdin.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading FEN from standard input\nError: %v\n", err)
		return ""
	}
	return strings.TrimSpace(fen)
}

func readDepth() int {
	fmt.Print("Enter depth: ")
	line, err := stdin.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading depth from standard input\nError: %v\n", err)
		return 0
	}

	depth, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		fmt.Printf("Invalid depth: %v\n", err)
		return 0
	}
	return depth
}

func runPerft(s *serina.Serina) {
	depth := readDepth()
	if depth <= 0 {
		return
	}

	start := time.Now()
	res, total := s.Chess.FastPerft(depth, s.Keys)
	elapsed := time.Since(start)
	for key, val := range res {
		fmt.Printf("%s: %d\n", key, val)
	}
	fmt.Printf("Total node found: %d\n", total)
	fmt.Printf("Took %d ms (%.2f seconds)\n", elapsed.Milliseconds(), elapsed.Seconds())
}

func runPerftInteractive() {
	// Read FEN string
	fen := readFen()
	if fen == "" {
		return
	}

	// Init serina
	s := serina.InitSerina(fen)
	if s == nil {
		return
	}

	// Perform perft
	runPerft(s)
}

func main() {
	// The engine speaks UCI by default, so it can be used directly by a GUI or
	// by a match runner such as cutechess-cli. Run `serina perft` to use the
	// interactive perft tool instead.
	if len(os.Args) > 1 && strings.EqualFold(os.Args[1], "perft") {
		runPerftInteractive()
		return
	}

	serina.RunUCI(os.Stdin, os.Stdout)
}
