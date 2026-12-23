# Project documentation

This folder describes the AI Knowledge Hub as it exists today.

## Documents

- [Architecture](architecture.md): components, request flows, and code ownership.
- [HTTP API](api.md): endpoints, payloads, responses, and error behavior.
- [Development](development.md): local setup, configuration, tests, and migrations.
- [Roadmap](roadmap.md): completed milestones and the next development slices.

## Current status

| Capability | Status |
| --- | --- |
| Go HTTP API | Complete |
| PostgreSQL document persistence | Complete |
| Direct Ollama chat | Complete |
| Document chunking | Complete |
| Ollama embeddings | Complete |
| pgvector storage | Complete |
| React and TypeScript interface | Complete |
| Registration and revocable JWT sessions | Complete |
| Per-user document access | Complete |
| Vector retrieval | Next |
| Answers grounded in documents | Planned |
| Citations | Planned |

The current ingestion path is synchronous. Creating a document only succeeds when
all chunks are embedded and the document and its chunks are committed atomically.
