package migrations

import "embed"

// Files holds the SQL migrations applied on startup.
//
//go:embed sql/*.sql
var Files embed.FS
