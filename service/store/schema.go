package store

import _ "embed"

// Schema is the Postgres schema, applied by pgstore.Migrate.
//
//go:embed schema.sql
var Schema string
