//go:build integration

package postgres

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"ai-knowledge-hub/internal/storage"
	"golang.org/x/crypto/bcrypt"
)

func TestStorePersistsDocumentsAcrossConnections(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	first, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open first connection: %v", err)
	}
	if err := first.Migrate(ctx); err != nil {
		first.Close()
		t.Fatalf("apply migrations: %v", err)
	}
	if err := first.Migrate(ctx); err != nil {
		first.Close()
		t.Fatalf("reapply migrations: %v", err)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("integration password"), bcrypt.MinCost)
	user, err := first.CreateUser(ctx, fmt.Sprintf("integration_%d", time.Now().UnixNano()), string(hash))
	if err != nil {
		first.Close()
		t.Fatalf("create user: %v", err)
	}
	other, err := first.CreateUser(ctx, fmt.Sprintf("integration_%d", time.Now().UnixNano()+1), string(hash))
	if err != nil {
		first.Close()
		t.Fatalf("create second user: %v", err)
	}
	doc, err := first.CreateDocumentWithChunks(ctx, user.ID, "Persistence test", "Stored in PostgreSQL", []storage.ChunkInput{
		{Position: 0, Content: "Stored in PostgreSQL", Embedding: []float32{0.1, 0.2, 0.3}},
	})
	if err != nil {
		first.Close()
		t.Fatalf("create document: %v", err)
	}
	first.Close()

	second, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open second connection: %v", err)
	}
	defer second.Close()
	defer func() { _, _ = second.pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", other.ID) }()
	defer func() { _, _ = second.pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID) }()
	defer func() {
		_, _ = second.pool.Exec(context.Background(), "DELETE FROM documents WHERE id = $1", doc.ID)
	}()
	var chunkCount int
	if err := second.pool.QueryRow(ctx, "SELECT COUNT(*) FROM document_chunks WHERE document_id = $1", doc.ID).Scan(&chunkCount); err != nil {
		t.Fatalf("count chunks: %v", err)
	}
	if chunkCount != 1 {
		t.Fatalf("chunk count = %d, want 1", chunkCount)
	}

	documents, err := second.ListDocuments(ctx, user.ID)
	if err != nil {
		t.Fatalf("list documents: %v", err)
	}
	otherDocuments, err := second.ListDocuments(ctx, other.ID)
	if err != nil || len(otherDocuments) != 0 {
		t.Fatalf("other user's documents = %#v, err = %v", otherDocuments, err)
	}
	for _, stored := range documents {
		if stored.ID == doc.ID && stored.Title == doc.Title && stored.Content == doc.Content {
			return
		}
	}
	t.Fatalf("document %s was not persisted", doc.ID)
}
