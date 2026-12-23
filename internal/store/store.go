package store

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Manager struct {
	Db *sql.DB
}

func (s *Manager) Initialize() {
	BASE_DIR, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}

	APP_DIR := filepath.Join(BASE_DIR, "hxlog")
	DB_PATH := filepath.Join(APP_DIR, "hxlog_data.db")

	DB_STRING := DB_PATH + "?_pragma=busy_timeout(5000)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_pragma=foreign_keys(1)"

	if err := os.MkdirAll(APP_DIR, 0o700); err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("sqlite", DB_STRING)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	s.Db = db
}

func (s *Manager) Migrate() {
	schemas := []string{SCHEMA_create_logs_table}

	for _, schema := range schemas {
		_, err := s.Db.Exec(schema)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func (s *Manager) NewQueries() *Queries {
	return &Queries{db: s.Db}
}

type Queries struct {
	db *sql.DB
}

func (q *Queries) AddLog(command string, directory string, exitCode int, start float64, end float64) error {
	_, err := q.db.Exec(INSERT_create_log, command, directory, exitCode, start, end)

	if err != nil {
		return fmt.Errorf("failed to add log to database: %d", err)
	}

	return nil
}
