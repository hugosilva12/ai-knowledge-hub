package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ai-knowledge-hub/document"
	"ai-knowledge-hub/internal/storage"
)

type Store struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, databaseURL string) (*Store, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database configuration: %w", err)
	}
	config.ConnConfig.RuntimeParams["application_name"] = "ai-knowledge-hub"

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) CreateDocument(ctx context.Context, ownerID int64, title, content string) (document.Document, error) {
	return s.CreateDocumentWithChunks(ctx, ownerID, title, content, nil)
}

func (s *Store) CreateDocumentWithChunks(ctx context.Context, ownerID int64, title, content string, chunks []storage.ChunkInput) (document.Document, error) {
	if ownerID <= 0 {
		return document.Document{}, storage.ErrInvalidOwner
	}
	if err := document.Validate(title, content); err != nil {
		return document.Document{}, err
	}
	for i, chunk := range chunks {
		if strings.TrimSpace(chunk.Content) == "" {
			return document.Document{}, fmt.Errorf("chunk %d content cannot be empty", i)
		}
		if len(chunk.Embedding) == 0 {
			return document.Document{}, fmt.Errorf("chunk %d embedding cannot be empty", i)
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return document.Document{}, fmt.Errorf("begin document transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const query = `
		INSERT INTO documents (owner_id, title, content)
		VALUES ($1, $2, $3)
		RETURNING id, title, content`

	var id int64
	var doc document.Document
	if err := tx.QueryRow(ctx, query, ownerID, title, content).Scan(&id, &doc.Title, &doc.Content); err != nil {
		return document.Document{}, fmt.Errorf("create document: %w", err)
	}
	doc.ID = strconv.FormatInt(id, 10)
	if err := insertChunks(ctx, tx, id, chunks); err != nil {
		return document.Document{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return document.Document{}, fmt.Errorf("commit document: %w", err)
	}
	return doc, nil
}

func insertChunks(ctx context.Context, tx pgx.Tx, documentID int64, chunks []storage.ChunkInput) error {
	const query = `
		INSERT INTO document_chunks (document_id, position, content, embedding)
		VALUES ($1, $2, $3, $4::vector)`

	for _, chunk := range chunks {
		vector, err := formatVector(chunk.Embedding)
		if err != nil {
			return fmt.Errorf("format chunk %d embedding: %w", chunk.Position, err)
		}
		if _, err := tx.Exec(ctx, query, documentID, chunk.Position, chunk.Content, vector); err != nil {
			return fmt.Errorf("create chunk %d: %w", chunk.Position, err)
		}
	}
	return nil
}

func formatVector(values []float32) (string, error) {
	if len(values) == 0 {
		return "", errors.New("embedding cannot be empty")
	}
	var builder strings.Builder
	builder.WriteByte('[')
	for i, value := range values {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return "", errors.New("embedding contains a non-finite value")
		}
		if i > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString(strconv.FormatFloat(float64(value), 'g', -1, 32))
	}
	builder.WriteByte(']')
	return builder.String(), nil
}

func (s *Store) ListDocuments(ctx context.Context, ownerID int64) ([]document.Document, error) {
	if ownerID <= 0 {
		return nil, storage.ErrInvalidOwner
	}
	const query = `
		SELECT id::text, title, content
		FROM documents
		WHERE owner_id = $1
		ORDER BY id`

	rows, err := s.pool.Query(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()

	documents := make([]document.Document, 0)
	for rows.Next() {
		var doc document.Document
		if err := rows.Scan(&doc.ID, &doc.Title, &doc.Content); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		documents = append(documents, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate documents: %w", err)
	}
	return documents, nil
}
