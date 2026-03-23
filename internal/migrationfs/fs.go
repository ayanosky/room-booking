// Package migrationfs embeds SQL migration files for use with goose.
package migrationfs

import "embed"

//go:embed files/*.sql
var FS embed.FS
