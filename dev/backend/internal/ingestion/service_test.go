package ingestion

import (
	"context"
	"testing"

	"ai-knowledge-hub/internal/storage"
)

type testEmbedder struct {
	inputs []string
}

func (e *testEmbedder) Embed(_ context.Context, inputs []string) ([][]float32, error) {
	e.inputs = append([]string(nil), inputs...)
	embeddings := make([][]float32, len(inputs))
	for i := range inputs {
		embeddings[i] = []float32{float32(i), 1}
	}
	return embeddings, nil
}

func TestIngestDocument(t *testing.T) {
	store := storage.NewMemoryStore()
	embedder := &testEmbedder{}
	chunker, err := NewChunker(10, 2)
	if err != nil {
		t.Fatalf("NewChunker() error: %v", err)
	}
	service := NewService(store, embedder, chunker)

	doc, err := service.IngestDocument(context.Background(), 1, "Go", "abcdefghijklmnopqrst")
	if err != nil {
		t.Fatalf("IngestDocument() error: %v", err)
	}
	if doc.ID != "1" || len(embedder.inputs) != 3 {
		t.Fatalf("document = %#v, embedded chunks = %#v", doc, embedder.inputs)
	}

	documents, err := store.ListDocuments(context.Background(), 1)
	if err != nil || len(documents) != 1 {
		t.Fatalf("stored documents = %#v, error = %v", documents, err)
	}
}
