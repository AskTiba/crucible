package quiz

import (
	"database/sql"
	"fmt"
	"testing"

	_ "modernc.org/sqlite"
)

func setupBenchDB(b *testing.B) *Engine {
	b.Helper()
	dbConn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		b.Fatalf("open db: %v", err)
	}
	b.Cleanup(func() { dbConn.Close() })

	_, err = dbConn.Exec(`
		CREATE TABLE questions (
			id TEXT PRIMARY KEY,
			fingerprint TEXT NOT NULL UNIQUE,
			domain TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'published',
			blueprint_ver TEXT NOT NULL DEFAULT 'v1.1',
			difficulty TEXT NOT NULL DEFAULT 'medium',
			question_text TEXT NOT NULL DEFAULT '',
			question_type TEXT NOT NULL DEFAULT 'single',
			choices TEXT NOT NULL DEFAULT '[]',
			correct_indices TEXT NOT NULL DEFAULT '[0]',
			explanation TEXT NOT NULL DEFAULT '',
			tags TEXT NOT NULL DEFAULT '[]',
			source TEXT NOT NULL DEFAULT 'test',
			times_used INTEGER NOT NULL DEFAULT 0,
			times_correct INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)`)
	if err != nil {
		b.Fatalf("create: %v", err)
	}

	// Seed 1285 v1.1 questions across 7 domains (matching real data)
	domains := []string{
		"Network Fundamentals", "Network Access", "IP Connectivity",
		"IP Services", "Security Fundamentals", "Automation and Programmability",
		"Subnetting",
	}
	counts := []int{483, 210, 147, 68, 123, 59, 195}

	tx, err := dbConn.Begin()
	if err != nil {
		b.Fatalf("begin tx: %v", err)
	}
	for di, domain := range domains {
		for i := 0; i < counts[di]; i++ {
			id := fmt.Sprintf("%s-%d", domain, i)
			fp := fmt.Sprintf("fp-%s-%d", domain, i)
			_, err := tx.Exec(
				`INSERT INTO questions (id, fingerprint, domain, blueprint_ver, difficulty) VALUES (?, ?, ?, 'v1.1', 'medium')`,
				id, fp, domain)
			if err != nil {
				tx.Rollback()
				b.Fatalf("insert: %v", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		b.Fatalf("commit: %v", err)
	}

	return NewEngine(dbConn)
}

func BenchmarkFetchQuestionIDs(b *testing.B) {
	engine := setupBenchDB(b)
	domains := []string{
		"Network Fundamentals", "Network Access", "IP Connectivity",
		"IP Services", "Security Fundamentals", "Automation and Programmability",
		"Subnetting",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ids, err := engine.fetchQuestionIDs("v1.1", domains, 50, "")
		if err != nil {
			b.Fatalf("fetch: %v", err)
		}
		if len(ids) != 50 {
			b.Fatalf("expected 50, got %d", len(ids))
		}
	}
}

func BenchmarkFetchQuestionIDsWithDifficulty(b *testing.B) {
	engine := setupBenchDB(b)
	domains := []string{
		"Network Fundamentals", "Network Access", "IP Connectivity",
		"IP Services", "Security Fundamentals", "Automation and Programmability",
		"Subnetting",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ids, err := engine.fetchQuestionIDs("v1.1", domains, 50, "hard")
		if err != nil {
			b.Fatalf("fetch: %v", err)
		}
		_ = ids
	}
}
