package storage

import (
	"context"
	"errors"

	"ai-knowledge-hub/document"
)

var ErrInvalidOwner = errors.New("invalid document owner")

type Store interface {
	CreateDocumentWithChunks(ctx context.Context, ownerID int64, title, content string, chunks []ChunkInput) (document.Document, error)
	ListDocuments(ctx context.Context, ownerID int64) ([]document.Document, error)
	Ping(ctx context.Context) error
}

type ChunkInput struct {
	Position  int
	Content   string
	Embedding []float32
}
