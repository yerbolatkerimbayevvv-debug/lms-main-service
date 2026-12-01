package migrations

import "embed"

// FS contains all .sql migrations, goose reads them on startup.
//
//go:embed *.sql
var FS embed.FS
