# Development

## Requirements

- Go 1.26.5 or later
- Docker with Docker Compose
- Ollama
- One generation model and one embedding model installed in Ollama

## Configuration

| Variable | Required | Example |
| --- | --- | --- |
| `POSTGRES_PORT` | No | `5432` |
| `DATABASE_URL` | Yes | `postgres://knowledge:knowledge@localhost:5432/knowledge_hub?sslmode=disable` |
| `OLLAMA_URL` | No | `http://localhost:11434` |
| `OLLAMA_MODEL` | Yes | `llama3.2:3b` |
| `OLLAMA_EMBEDDING_MODEL` | Yes | `embeddinggemma` |
| `AUTH_JWT_SECRET` | Yes | A stable secret of at least 32 bytes |
| `AUTH_COOKIE_SECURE` | No | `false` locally, `true` over HTTPS |
| `AUTH_ALLOWED_ORIGINS` | No | `http://localhost:5173,http://127.0.0.1:5173` |

## Local startup

From the repository root:

```bash
docker compose up -d
ollama pull llama3.2:3b
ollama pull embeddinggemma
```

When port `5432` is already in use, start Compose with another host port and use
the same port in `DATABASE_URL`:

```bash
POSTGRES_PORT=55432 docker compose up -d
export DATABASE_URL='postgres://knowledge:knowledge@localhost:55432/knowledge_hub?sslmode=disable'
```

Run `ollama serve` when Ollama is not already running as a system service. Then:

```bash
cd dev/backend
set -a
source .env.local
set +a
go run ./cmd/server
```

Create `.env.local` from the repository's `.env.example` first. Generate the
JWT secret with `openssl rand -base64 48` and keep it stable between restarts.
The file is ignored by Git. Accounts are created through the frontend or
`POST /auth/register`.

## Tests

```bash
cd dev/backend
go test -race ./...
go vet ./...
```

The regular test suite uses in-memory stores and simulated Ollama responses. The
PostgreSQL integration test requires Compose:

```bash
TEST_DATABASE_URL='postgres://knowledge:knowledge@localhost:5432/knowledge_hub?sslmode=disable' \
  go test -race -tags=integration ./internal/storage/postgres
```

## Migrations

Forward migrations are embedded into the server binary and applied on startup.
Applied versions are recorded in `schema_migrations`. An advisory transaction lock
makes concurrent startup safe and failed migrations roll back atomically.

Rollback remains an explicit operator action. Apply rollback files newest first.
Migration `000003` refuses to roll back while users or owned documents exist;
move or back up that data before applying its down file. Documents that existed
before the migration have no owner and are hidden from account queries until
ownership is assigned explicitly.

Migration `000002` removes stored chunks and the vector extension:

```bash
docker compose exec -T postgres psql -U knowledge -d knowledge_hub \
  < dev/backend/migrations/000002_create_document_chunks.down.sql
```

Migration `000001` removes all documents:

```bash
docker compose exec -T postgres psql -U knowledge -d knowledge_hub \
  < dev/backend/migrations/000001_create_documents.down.sql
```

Both rollback commands delete data. The server reapplies a rolled-back migration
on its next startup.

## External references

- [Ollama embedding API](https://docs.ollama.com/api/embed)
- [pgvector](https://github.com/pgvector/pgvector)

## Image publishing

`.github/workflows/images.yml` validates the backend and frontend, then builds
both Docker images. On pushes, it publishes them to:

- `ghcr.io/<owner>/ai-knowledge-hub/backend:<branch-or-sha>`
- `ghcr.io/<owner>/ai-knowledge-hub/frontend:<branch-or-sha>`

The workflow uses the repository `GITHUB_TOKEN` with `packages: write`; no
registry password is required. Pull requests only build. Tags beginning with
`v` also produce version tags, and `master` publishes `latest`.

The frontend image expects `BACKEND_URL` to point to a reachable backend on
its Docker network. The backend still requires PostgreSQL, Ollama and its
runtime environment variables; no credentials are baked into either image.
