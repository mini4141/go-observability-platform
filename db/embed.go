// Package db embeds the schema files.
package db

import _ "embed"

//go:embed clickhouse.sql
var ClickHouseSchema string

//go:embed postgres.sql
var PostgresSchema string
