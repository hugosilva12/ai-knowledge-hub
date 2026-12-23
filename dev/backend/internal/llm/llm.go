package llm

import (
	"context"
	"errors"
)

var ErrEmptyPrompt = errors.New("prompt cannot be empty")

type Generator interface {
	Generate(ctx context.Context, prompt string) (string, error)
}

type Embedder interface {
	Embed(ctx context.Context, inputs []string) ([][]float32, error)
}
