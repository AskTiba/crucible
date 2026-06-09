package quiz

import (
	"database/sql"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func setupExportTestDB(t *testing.T) *Engine {
	t.Helper()
	dbConn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { dbConn.Close() })

	_, err = dbConn.Exec(`
		CREATE TABLE quiz_sessions (
			id TEXT PRIMARY KEY,
			mode TEXT NOT NULL,
			profile_id TEXT NOT NULL DEFAULT 'default',
			question_count INTEGER NOT NULL DEFAULT 0,
			correct_count INTEGER NOT NULL DEFAULT 0,
			score REAL NOT NULL DEFAULT 0,
			duration_secs INTEGER NOT NULL DEFAULT 0,
			started_at TEXT NOT NULL DEFAULT (datetime('now')),
			completed_at TEXT,
			status TEXT NOT NULL DEFAULT 'in_progress',
			blueprint_ver TEXT NOT NULL DEFAULT 'v1.1',
			domains_selected TEXT NOT NULL DEFAULT '[]'
		);
		CREATE TABLE profile_stats (
			profile_id TEXT NOT NULL DEFAULT 'default',
			domain TEXT NOT NULL,
			total_attempted INTEGER NOT NULL DEFAULT 0,
			total_correct INTEGER NOT NULL DEFAULT 0,
			current_streak INTEGER NOT NULL DEFAULT 0,
			best_streak INTEGER NOT NULL DEFAULT 0,
			last_practiced TEXT,
			PRIMARY KEY (profile_id, domain)
		)`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}

	return NewEngine(dbConn)
}

func TestExportSessionsCSV_empty(t *testing.T) {
	engine := setupExportTestDB(t)
	csv, err := engine.ExportSessionsCSV("default")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 line (header), got %d", len(lines))
	}
	if !strings.HasPrefix(lines[0], "id,mode") {
		t.Errorf("unexpected header: %s", lines[0])
	}
}

func TestExportSessionsCSV(t *testing.T) {
	engine := setupExportTestDB(t)

	_, err := engine.db.Exec(`
		INSERT INTO quiz_sessions (id, mode, profile_id, question_count, correct_count, score, duration_secs, started_at, completed_at, status)
		VALUES ('s1', 'practice', 'default', 10, 7, 70.0, 300, '2026-01-01T10:00:00Z', '2026-01-01T10:05:00Z', 'completed')`)
	if err != nil {
		t.Fatalf("insert session: %v", err)
	}

	csv, err := engine.ExportSessionsCSV("default")
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	// header should be present
	if !strings.Contains(lines[0], "score") {
		t.Errorf("header missing score column: %s", lines[0])
	}

	// data row
	if !strings.Contains(lines[1], "s1") {
		t.Errorf("data missing session id: %s", lines[1])
	}
	if !strings.Contains(lines[1], "70.0") {
		t.Errorf("data missing score: %s", lines[1])
	}
}

func TestExportStatsCSV_empty(t *testing.T) {
	engine := setupExportTestDB(t)
	csv, err := engine.ExportStatsCSV("default")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 line (header), got %d", len(lines))
	}
}

func TestExportStatsCSV(t *testing.T) {
	engine := setupExportTestDB(t)

	_, err := engine.db.Exec(`
		INSERT INTO profile_stats (profile_id, domain, total_attempted, total_correct, current_streak, best_streak, last_practiced)
		VALUES ('default', 'Subnetting', 50, 35, 3, 8, '2026-06-01T12:00:00Z')`)
	if err != nil {
		t.Fatalf("insert stats: %v", err)
	}

	csv, err := engine.ExportStatsCSV("default")
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(csv), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	if !strings.Contains(lines[1], "Subnetting") {
		t.Errorf("data missing domain: %s", lines[1])
	}
	if !strings.Contains(lines[1], "70.0") {
		t.Errorf("expected 70%% accuracy, got: %s", lines[1])
	}
}

func TestExportStatsCSV_accuracyZero(t *testing.T) {
	engine := setupExportTestDB(t)

	_, err := engine.db.Exec(`
		INSERT INTO profile_stats (profile_id, domain, total_attempted, total_correct, current_streak, best_streak)
		VALUES ('default', 'Empty', 0, 0, 0, 0)`)
	if err != nil {
		t.Fatalf("insert stats: %v", err)
	}

	csv, err := engine.ExportStatsCSV("default")
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	if !strings.Contains(csv, "0.0") {
		t.Errorf("expected 0.0 accuracy for zero-attempt domain: %s", csv)
	}
}
