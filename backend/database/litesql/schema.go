package litesql

import _ "embed"

// Schema creates every table the backend uses, in an empty SQLite database.
//
//go:embed schema.sql
var Schema string
