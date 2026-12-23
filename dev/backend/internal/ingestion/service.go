package ingestion

import (
	"context"
	"errors"
	"fmt"

	"ai-knowledge-hub/document"
	"ai-knowledge-hub/internal/llm"
	"ai-knowledge-hub/internal/storage"
)

type Service struct {
	store    storage.Store
	embedder llm.Embedder
	chunker  Chunker
}

func NewService(store storage.Store, embedder llm.Embedder, chunker Chunker) *Service {
	return &Service{store: store, embedder: embedder, chunker: chunker}
}

func (s *Service) IngestDocument(ctx context.Context, ownerID int64, title, content string) (document.Document, error) {
	if err := document.Validate(title, content); err != nil {
		return document.Document{}, err
	}

	contents := s.chunker.Split(content)
	if len(contents) == 0 {
		return document.Document{}, document.ErrEmptyContent
	}
	embeddings, err := s.embedder.Embed(ctx, contents)
	if err != nil {
		return document.Document{}, fmt.Errorf("embed document chunks: %w", err)
	}
	if len(embeddings) != len(contents) {
		return document.Document{}, errors.New("embedding count does not match chunk count")
	}

	chunks := make([]storage.ChunkInput, len(contents))
	for i := range contents {
		if len(embeddings[i]) == 0 {
			return document.Document{}, fmt.Errorf("embedding %d cannot be empty", i)
		}
		chunks[i] = storage.ChunkInput{
			Position:  i,
			Content:   contents[i],
			Embedding: embeddings[i],
		}
	}
	return s.store.CreateDocumentWithChunks(ctx, ownerID, title, content, chunks)
}
