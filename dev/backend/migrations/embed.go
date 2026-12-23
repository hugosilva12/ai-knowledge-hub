package migrations

import "embed"

// Files contains the ordered SQL migrations applied by the PostgreSQL store.
//
//go:embed *.up.sql
var Files embed.FS
