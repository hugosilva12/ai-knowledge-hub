package ingestion

import (
	"errors"
	"strings"
)

const (
	DefaultChunkSize    = 1_000
	DefaultChunkOverlap = 200
)

type Chunker struct {
	size    int
	overlap int
}

func NewChunker(size, overlap int) (Chunker, error) {
	if size <= 0 {
		return Chunker{}, errors.New("chunk size must be positive")
	}
	if overlap < 0 || overlap >= size {
		return Chunker{}, errors.New("chunk overlap must be smaller than chunk size")
	}
	return Chunker{size: size, overlap: overlap}, nil
}

func (c Chunker) Split(content string) []string {
	runes := []rune(strings.TrimSpace(content))
	if len(runes) == 0 {
		return []string{}
	}

	chunks := make([]string, 0, (len(runes)+c.size-1)/c.size)
	for start := 0; start < len(runes); {
		end := min(start+c.size, len(runes))
		chunk := strings.TrimSpace(string(runes[start:end]))
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
		if end == len(runes) {
			break
		}
		start = end - c.overlap
	}
	return chunks
}
