# Architecture

## Components

```mermaid
flowchart LR
    Client --> API[Go HTTP API]
    API --> Chat[Chat handler]
    API --> Ingestion[Ingestion service]
    Chat --> Generator[Ollama generation]
    Ingestion --> Chunker
    Ingestion --> Embedder[Ollama embeddings]
    Ingestion --> Store[PostgreSQL store]
    Store --> PostgreSQL[(PostgreSQL + pgvector)]
```

The API owns HTTP validation and status codes. Business workflows live outside the
handlers. PostgreSQL owns durable documents and vector data. Ollama provides text
generation and embeddings through separate configured models.

## Accounts and access

Users register and log in with a username and password. Password hashes and
revocable sessions live in PostgreSQL. The API signs a 12-hour JWT, sends it in
an HttpOnly cookie, and checks its session in the database on each request.
Document reads and writes are scoped to the authenticated user. Existing
documents without an owner remain stored but are not returned to any account.

## Document ingestion

`POST /documents` follows this sequence:

1. Validate title and content.
2. Split content into 1,000-rune chunks with a 200-rune overlap.
3. Send all chunks to Ollama's embedding endpoint in one request.
4. Start a PostgreSQL transaction.
5. Insert the document and every chunk with its embedding.
6. Commit the transaction.

An embedding or database failure returns an error and leaves no partially stored
document. The vector column has no fixed dimension so the configured Ollama model
defines the dimension. Changing embedding models requires re-embedding existing
chunks before similarity search can combine old and new data safely.

## Direct chat

`POST /chat` sends the question directly to Ollama. It does not retrieve document
chunks yet. Vector retrieval and prompt grounding are the next RAG milestone.

## Code ownership

| Path | Responsibility |
| --- | --- |
| `cmd/server` | Configuration and process startup |
| `internal/api` | HTTP routes and response mapping |
| `internal/auth` | Registration, login, JWT validation, and session handling |
| `internal/ingestion` | Chunking and ingestion workflow |
| `internal/llm` | Generation and embedding contracts |
| `internal/llm/ollama` | Ollama HTTP client |
| `internal/storage` | Storage contract and in-memory test store |
| `internal/storage/postgres` | PostgreSQL persistence and migration runner |
| `migrations` | Embedded forward and rollback SQL migrations |
