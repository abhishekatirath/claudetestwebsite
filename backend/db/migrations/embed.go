// Package migrations embeds the SQL migration files into the Go binary so the
// API and the migrate command always carry the matching schema.
package migrations

import "embed"

// FS holds every *.sql migration in this folder.
//
//go:embed *.sql
var FS embed.FS
