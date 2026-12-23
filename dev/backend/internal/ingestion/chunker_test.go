package ingestion

import (
	"strings"
	"testing"
)

func TestChunkerSplitWithOverlap(t *testing.T) {
	chunker, err := NewChunker(10, 2)
	if err != nil {
		t.Fatalf("NewChunker() error: %v", err)
	}

	chunks := chunker.Split("abcdefghijklmnopqrst")
	want := []string{"abcdefghij", "ijklmnopqr", "qrst"}
	if len(chunks) != len(want) {
		t.Fatalf("chunk count = %d, want %d: %#v", len(chunks), len(want), chunks)
	}
	for i := range want {
		if chunks[i] != want[i] {
			t.Fatalf("chunk %d = %q, want %q", i, chunks[i], want[i])
		}
	}
}

func TestChunkerHandlesUnicodeByRune(t *testing.T) {
	chunker, err := NewChunker(3, 1)
	if err != nil {
		t.Fatalf("NewChunker() error: %v", err)
	}
	chunks := chunker.Split("áéíóú")
	if strings.Join(chunks, "|") != "áéí|íóú" {
		t.Fatalf("chunks = %#v", chunks)
	}
}

func TestNewChunkerValidation(t *testing.T) {
	if _, err := NewChunker(0, 0); err == nil {
		t.Fatal("NewChunker() accepted zero size")
	}
	if _, err := NewChunker(10, 10); err == nil {
		t.Fatal("NewChunker() accepted overlap equal to size")
	}
}
