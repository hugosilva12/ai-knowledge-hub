# Roadmap

## Completed

### Go and HTTP foundation

- Standard-library HTTP server
- Health endpoint
- Document validation
- Endpoint and concurrency tests

### PostgreSQL persistence

- Durable documents
- Transaction-safe storage
- Versioned embedded migrations
- Docker Compose environment

### LLM integration

- Direct `POST /chat`
- Ollama generation client
- Timeouts and bounded responses
- Simulated provider tests

### RAG ingestion foundation

- Unicode-safe overlapping chunks
- Batch embeddings through Ollama
- `document_chunks` table with pgvector
- Atomic document and chunk persistence

### Web interface and accounts

- React and TypeScript interface for documents and chat
- Open registration, bcrypt password hashes, JWT cookies and revocable sessions
- Per-user document isolation

## Next: vector retrieval

1. Embed the user's question with the configured embedding model.
2. Query the nearest chunks using cosine distance.
3. Return chunk content, document metadata, and similarity score.
4. Add retrieval tests with controlled vectors.

## After retrieval

1. Build a grounded prompt from the retrieved chunks.
2. Generate the answer through Ollama.
3. Return citations identifying the source documents and chunks.
4. Add streaming responses with Server-Sent Events.
5. Store conversations and messages.
