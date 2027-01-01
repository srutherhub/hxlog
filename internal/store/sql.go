package store

import _ "embed"

//go:embed sql/create_logs_table.sql
var SCHEMA_create_logs_table string

//go:embed sql/create_log.sql
var INSERT_create_log string

//go:embed sql/get_top_logs.sql
var GET_get_top_logs string

//go:embed sql/delete_all_logs.sql
var DELETE_delete_all_logs string