package migrations

import "embed"

// FS embeds all versioned SQL up and down migration files.
//
//go:embed *.sql
var FS embed.FS
