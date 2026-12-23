package storage

import (
	"context"
	"strconv"
	"sync"

	"ai-knowledge-hub/document"
)

type MemoryStore struct {
	mu        sync.RWMutex
	documents []document.Document
	owners    map[string]int64
	chunks    map[string][]ChunkInput
	nextID    uint64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		documents: make([]document.Document, 0),
		owners:    make(map[string]int64),
		chunks:    make(map[string][]ChunkInput),
		nextID:    1,
	}
}

func (s *MemoryStore) CreateDocument(ctx context.Context, ownerID int64, title, content string) (document.Document, error) {
	return s.CreateDocumentWithChunks(ctx, ownerID, title, content, nil)
}

func (s *MemoryStore) CreateDocumentWithChunks(ctx context.Context, ownerID int64, title, content string, chunks []ChunkInput) (document.Document, error) {
	if ownerID <= 0 {
		return document.Document{}, ErrInvalidOwner
	}
	if err := ctx.Err(); err != nil {
		return document.Document{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	doc, err := document.NewDocument(strconv.FormatUint(s.nextID, 10), title, content)
	if err != nil {
		return document.Document{}, err
	}
	s.nextID++
	s.documents = append(s.documents, doc)
	s.owners[doc.ID] = ownerID
	s.chunks[doc.ID] = cloneChunks(chunks)
	return doc, nil
}

func (s *MemoryStore) ListDocuments(ctx context.Context, ownerID int64) ([]document.Document, error) {
	if ownerID <= 0 {
		return nil, ErrInvalidOwner
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	documents := make([]document.Document, 0)
	for _, doc := range s.documents {
		if s.owners[doc.ID] == ownerID {
			documents = append(documents, doc)
		}
	}
	return documents, nil
}

func (s *MemoryStore) Ping(ctx context.Context) error {
	return ctx.Err()
}

func cloneChunks(chunks []ChunkInput) []ChunkInput {
	cloned := make([]ChunkInput, len(chunks))
	for i, chunk := range chunks {
		cloned[i] = chunk
		cloned[i].Embedding = append([]float32(nil), chunk.Embedding...)
	}
	return cloned
}
