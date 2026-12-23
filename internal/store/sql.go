package store

import _ "embed"

//go:embed sql/create_logs_table.sql
var SCHEMA_create_logs_table string

//go:embed sql/create_log.sql
var INSERT_create_log string
