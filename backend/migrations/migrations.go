// Package migrations embeds the SQL files applied at backend startup.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
