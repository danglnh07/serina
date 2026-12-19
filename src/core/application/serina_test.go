package serina

import (
	"slices"
	"testing"

	"serina/src/core/engine"
)

func TestNewSerinaCreatesIndependentKeys(t *testing.T) {
	first, err := NewSerina("8/8/8/8/8/8/8/K6k w - - 0 1")
	if err != nil {
		t.Fatalf("NewSerina error: %v", err)
	}
	second, err := NewSerina("8/8/8/8/8/8/8/K6k w - - 0 1")
	if err != nil {
		t.Fatalf("NewSerina error: %v", err)
	}

	if slices.Equal(first.Keys, second.Keys) {
		t.Fatal("NewSerina produced identical keys for two sessions")
	}
	if len(first.History) != 0 {
		t.Fatalf("History length = %d, want 0", len(first.History))
	}
}

func TestSerinaWithFENReusesKeys(t *testing.T) {
	base, err := NewSerina("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		t.Fatalf("NewSerina error: %v", err)
	}
	base.History = append(base.History, 42)
	baseChess := base.Chess
	baseHistoryLen := len(base.History)

	next, err := base.WithFEN("8/8/8/8/8/8/8/K6k b - - 0 1")
	if err != nil {
		t.Fatalf("WithFEN error: %v", err)
	}

	if !slices.Equal(next.Keys, base.Keys) {
		t.Fatal("WithFEN did not reuse the Zobrist keys")
	}
	if len(next.History) != 0 {
		t.Fatalf("WithFEN History length = %d, want 0", len(next.History))
	}
	if next.Chess == baseChess {
		t.Fatal("WithFEN reused the Chess pointer")
	}
	if next.Chess.SideToMove != engine.Black {
		t.Fatalf("SideToMove = %d, want black", next.Chess.SideToMove)
	}
	if len(base.History) != baseHistoryLen {
		t.Fatal("WithFEN modified the original history")
	}

	// The key slice is independent, so mutating next cannot affect base.
	next.Keys[0]++
	if slices.Equal(next.Keys, base.Keys) {
		t.Fatal("WithFEN keys alias the original key slice")
	}
}

func TestSerinaWithFENRejectsInvalidFEN(t *testing.T) {
	base, err := NewSerina("8/8/8/8/8/8/8/K6k w - - 0 1")
	if err != nil {
		t.Fatalf("NewSerina error: %v", err)
	}
	if _, err := base.WithFEN("not a fen"); err == nil {
		t.Fatal("WithFEN accepted an invalid FEN")
	}
}
