// Package migrations holds the database schema.
package migrations

import _ "embed"

// Schema creates the tables. It can be applied any number of times.
//
//go:embed 001_init.sql
var Schema string
