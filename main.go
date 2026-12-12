package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	serina "serina/src/core/application"
)

func readFen() string {
	reader := bufio.NewReader(os.Stdout)
	fmt.Print("Enter FEN: ")
	fen, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading FEN from standard input\nError: %v\n", err)
		readFen()
	}
	fen = strings.TrimSpace(fen)
	return fen
}

func readDepth() int {
	fmt.Print("Enter depth: ")

	var depth int
	if _, err := fmt.Scanf("%d\n", &depth); err != nil {
		fmt.Printf("Error reading depth from standard input\nError: %v\n", err)
		readDepth()
	}

	return depth
}

func runPerft(serina *serina.Serina) {
	depth := readDepth()

	start := time.Now()
	res, total := serina.Chess.FastPerft(depth, serina.Keys)
	elapsed := time.Since(start)
	for key, val := range res {
		fmt.Printf("%s: %d\n", key, val)
	}
	fmt.Printf("Total node found: %d\n", total)
	fmt.Printf("Took %d ms (%.2f seconds)\n", elapsed.Milliseconds(), elapsed.Seconds())
}

func main() {
	// Read FEN string
	fen := readFen()

	// Init serina
	serina := serina.InitSerina(fen)

	// Perform perft
	runPerft(serina)
}
