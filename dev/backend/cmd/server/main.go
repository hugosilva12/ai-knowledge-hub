package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"ai-knowledge-hub/internal/api"
	"ai-knowledge-hub/internal/auth"
	"ai-knowledge-hub/internal/ingestion"
	"ai-knowledge-hub/internal/llm/ollama"
	"ai-knowledge-hub/internal/storage/postgres"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	connectCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	store, err := postgres.Open(connectCtx, databaseURL)
	if err != nil {
		cancel()
		log.Fatalf("database startup failed: %v", err)
	}
	if err := store.Migrate(connectCtx); err != nil {
		cancel()
		store.Close()
		log.Fatalf("database migration failed: %v", err)
	}
	cancel()
	defer store.Close()
	authManager, err := auth.New(store, os.Getenv("AUTH_JWT_SECRET"), os.Getenv("AUTH_COOKIE_SECURE") == "true", os.Getenv("AUTH_ALLOWED_ORIGINS"))
	if err != nil {
		log.Fatal(err)
	}

	ollamaModel := os.Getenv("OLLAMA_MODEL")
	if ollamaModel == "" {
		log.Fatal("OLLAMA_MODEL is required")
	}
	ollamaURL := os.Getenv("OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}
	generator, err := ollama.New(ollamaURL, ollamaModel, nil)
	if err != nil {
		log.Fatalf("Ollama configuration failed: %v", err)
	}
	embeddingModel := os.Getenv("OLLAMA_EMBEDDING_MODEL")
	if embeddingModel == "" {
		log.Fatal("OLLAMA_EMBEDDING_MODEL is required")
	}
	embedder, err := ollama.New(ollamaURL, embeddingModel, nil)
	if err != nil {
		log.Fatalf("Ollama embedding configuration failed: %v", err)
	}
	chunker, err := ingestion.NewChunker(ingestion.DefaultChunkSize, ingestion.DefaultChunkOverlap)
	if err != nil {
		log.Fatalf("chunker configuration failed: %v", err)
	}
	ingester := ingestion.NewService(store, embedder, chunker)

	server := &http.Server{
		Addr:              ":8081",
		Handler:           authManager.Wrap(api.NewServer(store, generator, ingester).Handler()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("server listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server stopped: %v", err)
	}
}
