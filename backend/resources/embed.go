// Package resources embeds the files the binary ships with
package resources

import "embed"

// Migrations holds the goose migrations of the SQLite database
//
//go:embed migrations
var Migrations embed.FS
