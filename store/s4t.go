package store

import (
	"database/sql"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

func DefaultDBDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "ghstars"), nil
}

func DBPath(username, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(dir, username+".db"), nil
}

// Open opens the SQLite DB at path and runs all embedded migrations.
// migrationsFS must contain the migrations/ directory.
func Open(path string, migrationsFS fs.FS) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	goose.SetBaseFS(migrationsFS)
	if err := goose.SetDialect("sqlite3"); err != nil {
		return nil, err
	}
	if err := goose.Up(db, "migrations"); err != nil {
		return nil, err
	}
	return db, nil
}

// Storage defines the methods a key-value storage should implement.
// Here we use generics to allow any type that can be marshalled to JSON.
type Storage[T any] struct {
	db *sql.DB
}

// NewStorage initializes and returns a new instance of Storage backed by an existing DB.
func NewStorage[T any](db *sql.DB) *Storage[T] {
	return &Storage[T]{db: db}
}

// Set stores a value associated with a key. It inserts or updates the value in the table.
func (s *Storage[T]) Set(key string, value T) error {
	// Convert the value to JSON
	valueJSON, err := json.Marshal(value)
	if err != nil {
		return err
	}

	// Using Upsert to either insert or update the existing record
	_, err = s.db.Exec("INSERT INTO storage(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value", key, string(valueJSON))
	if err != nil {
		return err
	}

	return nil
}

// Get retrieves the value associated with a key and unmarshals it into the passed reference.
func (s *Storage[T]) Get(key string, value *T) error {
	var valueJSON string
	err := s.db.QueryRow("SELECT value FROM storage WHERE key = ?", key).Scan(&valueJSON)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(valueJSON), value)
	if err != nil {
		return err
	}

	return nil
}
