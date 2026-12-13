// Package migrations embeds the SQL migration files so they ship inside the
// application binary. No external migrations directory is required at runtime.
package migrations

import "embed"

// Files contains every migration in this package.
//
//go:embed *.sql
var Files embed.FS
