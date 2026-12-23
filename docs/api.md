# HTTP API

The API listens on `http://localhost:8081` by default. JSON endpoints reject
unknown fields and request bodies larger than 1 MiB.

All endpoints except `/health`, `/auth/register` and `/auth/login` require a JWT cookie. POST
requests use `Content-Type: application/json`. Unauthenticated requests return
`401 Unauthorized`.

## Authentication

`POST /auth/register` accepts `{"username":"alice","password":"..."}` and creates
an account. Usernames use 3–32 lowercase letters, digits or underscores;
passwords use 8–72 bytes. `POST /auth/login` accepts the same payload. Both
return `{"username":"alice"}` with an HttpOnly, SameSite=Strict JWT cookie.
`GET /auth/session` checks the current session. `POST /auth/logout` revokes it
in PostgreSQL and clears the cookie. Sessions expire after 12 hours. Registration
and login are rate limited per client address. Browser POST requests must come
from the API origin or an origin listed in `AUTH_ALLOWED_ORIGINS`.

## Health

```http
GET /health
```

Returns `200 OK` with `ok` when PostgreSQL is reachable. Returns `503 Service
Unavailable` when the database health check fails.

## List documents

Only documents owned by the authenticated account are returned.

```http
GET /documents
```

Successful response:

```json
[
  {
    "id": "1",
    "title": "Go contexts",
    "content": "context.Context carries deadlines and cancellation signals."
  }
]
```

## Ingest a document

```http
POST /documents
Content-Type: application/json
```

```json
{
  "title": "Go contexts",
  "content": "context.Context carries deadlines and cancellation signals."
}
```

Returns `201 Created` after chunking, embedding, and transactional persistence.
Validation failures return `400 Bad Request`. Embedding or persistence failures
return `500 Internal Server Error`.

## Direct chat

```http
POST /chat
Content-Type: application/json
```

```json
{
  "question": "What is context.Context in Go?"
}
```

Successful response:

```json
{
  "answer": "context.Context carries deadlines, cancellation signals, and request-scoped values."
}
```

Questions are limited to 8,000 bytes. Ollama failures return `502 Bad Gateway`.
The answer currently comes from the model's own knowledge rather than stored
documents.
