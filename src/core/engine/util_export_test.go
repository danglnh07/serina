package engine

import (
	"slices"
	"testing"
)

func TestExportedBitboardHelpers(t *testing.T) {
	if got := ToIndex("e2"); got != 11 {
		t.Fatalf("ToIndex(e2) = %d, want 11", got)
	}
	if got := ToIndex("A8"); got != 63 {
		t.Fatalf("ToIndex(A8) = %d, want 63", got)
	}
	if got := ToAlgebraic(0); got != "h1" {
		t.Fatalf("ToAlgebraic(0) = %q, want h1", got)
	}
	if got := ToAlgebraic(63); got != "a8" {
		t.Fatalf("ToAlgebraic(63) = %q, want a8", got)
	}
	if !IsValidIndex(0) || !IsValidIndex(63) || IsValidIndex(-1) || IsValidIndex(64) {
		t.Fatal("IsValidIndex returned an unexpected result")
	}

	if GetRankIndex(11) != 1 || GetFileIndex(11) != 4 {
		t.Fatalf("rank/file for e2 = %d/%d, want 1/4", GetRankIndex(11), GetFileIndex(11))
	}

	board := uint64(1)<<11 | uint64(1)<<0 | uint64(1)<<63
	if !IsPieceAtIndex(board, 11) || IsPieceAtIndex(board, 7) {
		t.Fatal("IsPieceAtIndex returned an unexpected result")
	}
	if got, want := SetBits(board), []int{0, 11, 63}; !slices.Equal(got, want) {
		t.Fatalf("SetBits = %v, want %v", got, want)
	}

	toggled := uint64(0)
	ToggleBit(11, &toggled)
	if toggled != uint64(1)<<11 {
		t.Fatalf("ToggleBit set = %#x", toggled)
	}
	ToggleBit(11, &toggled)
	if toggled != 0 {
		t.Fatalf("ToggleBit clear = %#x", toggled)
	}
}

func TestPieceAt(t *testing.T) {
	chess := NewChess()
	if err := chess.FEN("8/8/8/3q4/8/8/8/K6k w - - 0 1"); err != nil {
		t.Fatalf("FEN error: %v", err)
	}

	if got := chess.PieceAt(ToIndex("d5")); got != BlackQueen {
		t.Fatalf("PieceAt(d5) = %d, want BlackQueen", got)
	}
	if got := chess.PieceAt(ToIndex("a1")); got != WhiteKing {
		t.Fatalf("PieceAt(a1) = %d, want WhiteKing", got)
	}
	if got := chess.PieceAt(ToIndex("e4")); got != -1 {
		t.Fatalf("PieceAt(e4) = %d, want -1", got)
	}
	if got := chess.PieceAt(64); got != -1 {
		t.Fatalf("PieceAt(64) = %d, want -1", got)
	}

	var empty *Chess
	if got := empty.PieceAt(0); got != -1 {
		t.Fatalf("nil PieceAt = %d, want -1", got)
	}
}
