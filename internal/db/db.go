package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "/tmp"
	}
	dir := filepath.Join(home, ".cisco-quiz")
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
	}
	return filepath.Join(dir, "cisco-quiz.db")
}

func Init(dbPath string) error {
	if dbPath == "" {
		dbPath = DefaultPath()
	}

	var err error
	DB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Performance optimizations
	pragmas := []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA synchronous = NORMAL",
		"PRAGMA cache_size = -8000",
		"PRAGMA foreign_keys = ON",
		"PRAGMA temp_store = MEMORY",
		"PRAGMA mmap_size = 30000000000",
	}
	for _, p := range pragmas {
		if _, err := DB.Exec(p); err != nil {
			return fmt.Errorf("pragma failed (%s): %w", p, err)
		}
	}

	DB.SetMaxOpenConns(1) // SQLite doesn't benefit from multiple connections

	if err := runMigrations(DB); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Printf("Database connected: %s (WAL mode)", dbPath)
	return nil
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}

// ResolveDBPath returns the path respecting CISCOSQLITE_PATH env var,
// falling back to the environment variable, then default.
func ResolveDBPath(path string) string {
	if path != "" {
		return path
	}
	if env := os.Getenv("CISCOSQLITE_PATH"); env != "" {
		return env
	}
	return DefaultPath()
}

func init() {
	// Lock to one thread for SQLite (not strictly necessary with modernc,
	// but good practice)
	runtime.LockOSThread()
}
