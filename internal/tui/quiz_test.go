package tui

import (
	"database/sql"
	"encoding/json"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	_ "modernc.org/sqlite"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/quiz"
)

// ── Domain selection unit tests ────────────────────────────────

func TestDomainSelect_initialState(t *testing.T) {
	m := Model{
		state:           stateDomainSelect,
		allDomains:      []string{"IP Connectivity", "Network Access", "Security"},
		selectedDomains: []int{0, 2},
		requestedCount:  10,
		blueprintVer:    "v1.1",
		width:           80,
	}

	v := m.View()

	if !containsStr(v, "IP Connectivity") {
		t.Error("view should contain domain name")
	}
	if !containsStr(v, "SELECT DOMAINS") {
		t.Error("view should contain title")
	}
	if !containsStr(v, "2/3") {
		t.Error("view should show selected count 2/3")
	}
}

func TestDomainSelect_toggleOn(t *testing.T) {
	m := Model{
		state:           stateDomainSelect,
		allDomains:      []string{"DomA", "DomB", "DomC"},
		selectedDomains: []int{0},
	}

	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	updated := m2.(Model)

	if cmd != nil {
		t.Error("toggle should not produce a command")
	}
	if len(updated.selectedDomains) != 2 {
		t.Fatalf("expected 2 selected, got %d", len(updated.selectedDomains))
	}
	if !containsInt(updated.selectedDomains, 1) {
		t.Error("domain index 1 should be selected after pressing 2")
	}
}

func TestDomainSelect_toggleOff(t *testing.T) {
	m := Model{
		state:           stateDomainSelect,
		allDomains:      []string{"DomA", "DomB", "DomC"},
		selectedDomains: []int{0, 1, 2},
	}

	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	updated := m2.(Model)

	if cmd != nil {
		t.Error("toggle should not produce a command")
	}
	if len(updated.selectedDomains) != 2 {
		t.Fatalf("expected 2 selected, got %d", len(updated.selectedDomains))
	}
	if containsInt(updated.selectedDomains, 0) {
		t.Error("domain index 0 should be deselected after pressing 1")
	}
}

func TestDomainSelect_enterWithSelection(t *testing.T) {
	m := Model{
		state:           stateDomainSelect,
		allDomains:      []string{"DomA", "DomB", "DomC"},
		selectedDomains: []int{0, 2},
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter with selection should return a command")
	}
}

func TestDomainSelect_enterWithoutSelection(t *testing.T) {
	m := Model{
		state:           stateDomainSelect,
		allDomains:      []string{"DomA", "DomB"},
		selectedDomains: []int{},
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Error("enter with no selection should not start")
	}
}

func TestDomainSelect_quit(t *testing.T) {
	m := Model{
		state:           stateDomainSelect,
		allDomains:      []string{"DomA", "DomB"},
		selectedDomains: []int{0, 1},
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if !isQuitCmd(cmd) {
		t.Error("q should quit")
	}
}

func TestDomainSelect_outOfRangeKey(t *testing.T) {
	m := Model{
		state:           stateDomainSelect,
		allDomains:      []string{"DomA"},
		selectedDomains: []int{0},
	}

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'9'}})
	updated := m2.(Model)

	if len(updated.selectedDomains) != 1 {
		t.Error("key 9 should be ignored for a single-domain list")
	}
}

// ── sessionStartedMsg handling ─────────────────────────────────

func TestSessionStartedMsg_success(t *testing.T) {
	m := Model{
		state:       stateDomainSelect,
		allDomains:  []string{"DomA"},
		domainStats: make(map[string]*domainStat),
	}

	msg := sessionStartedMsg{
		session: &quiz.Session{TotalCount: 5},
		question: &db.Question{
			QuestionText: "Test?",
			Choices:      []db.Choice{{ID: "A", Text: "opt"}},
		},
	}
	m2, cmd := m.Update(msg)
	updated := m2.(Model)

	if cmd != nil {
		t.Error("successful start should not produce a command")
	}
	if updated.state != stateQuestion {
		t.Errorf("expected stateQuestion, got %d", updated.state)
	}
}

func TestSessionStartedMsg_error(t *testing.T) {
	m := Model{state: stateDomainSelect}

	msg := sessionStartedMsg{err: errTest}
	m2, cmd := m.Update(msg)
	updated := m2.(Model)

	if cmd != nil {
		t.Error("error should not produce a command")
	}
	if updated.state != stateError {
		t.Errorf("expected stateError, got %d", updated.state)
	}
	if updated.errMsg != errTest.Error() {
		t.Errorf("expected errMsg %q, got %q", errTest.Error(), updated.errMsg)
	}
}

func TestSessionStartedMsg_errorKeyQuits(t *testing.T) {
	m := Model{state: stateError, errMsg: "test error"}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if !isQuitCmd(cmd) {
		t.Error("key press in stateError should quit")
	}
}

// ── DomainPicker integration tests ─────────────────────────────

func TestDomainPicker_withDomainsFlag(t *testing.T) {
	cleanDB := newTestDB(t)

	engine := quiz.NewEngine(cleanDB)
	_, err := engine.StartSession("practice", "v1.1", "default", []string{"DomA"}, 5, "")
	if err == nil {
		t.Fatal("expected error with no questions")
	}
	// DomainPicker should also fail with no questions since it calls StartSession
	_, err = DomainPicker(engine, []string{"DomA"}, 5, "v1.1", "", "default")
	if err == nil {
		t.Fatal("expected error with no questions in DB")
	}
}

func TestDomainPicker_withDomainsFlagSeededDB(t *testing.T) {
	cleanDB := newTestDB(t)
	seedQuestion(t, cleanDB, "q1", "DomA", `["choice A","choice B"]`, `[0]`, "v1.1")

	engine := quiz.NewEngine(cleanDB)
	m, err := DomainPicker(engine, []string{"DomA"}, 5, "v1.1", "", "default")
	if err != nil {
		t.Fatalf("DomainPicker failed: %v", err)
	}
	if m.state != stateQuestion {
		t.Fatalf("expected stateQuestion (skip picker), got %d", m.state)
	}
	if m.question == nil {
		t.Fatal("expected question to be loaded")
	}
}

func TestDomainPicker_noDomainsShowsPicker(t *testing.T) {
	cleanDB := newTestDB(t)
	seedQuestion(t, cleanDB, "q1", "DomA", `["choice A"]`, `[0]`, "v1.1")

	engine := quiz.NewEngine(cleanDB)
	m, err := DomainPicker(engine, nil, 5, "v1.1", "", "default")
	if err != nil {
		t.Fatalf("DomainPicker failed: %v", err)
	}
	if m.state != stateDomainSelect {
		t.Fatalf("expected stateDomainSelect, got %d", m.state)
	}
	if len(m.allDomains) != 1 {
		t.Fatalf("expected 1 domain, got %d: %v", len(m.allDomains), m.allDomains)
	}
	if m.allDomains[0] != "DomA" {
		t.Errorf("expected DomA, got %s", m.allDomains[0])
	}
}

func TestDomainPicker_emptyDomainsShowsPicker(t *testing.T) {
	cleanDB := newTestDB(t)
	seedQuestion(t, cleanDB, "q1", "DomA", `["choice A"]`, `[0]`, "v1.1")

	engine := quiz.NewEngine(cleanDB)
	m, err := DomainPicker(engine, []string{}, 5, "v1.1", "", "default")
	if err != nil {
		t.Fatalf("DomainPicker failed: %v", err)
	}
	if m.state != stateDomainSelect {
		t.Fatalf("expected stateDomainSelect, got %d", m.state)
	}
}

func TestDomainPicker_noQuestionsForVersion(t *testing.T) {
	cleanDB := newTestDB(t)

	engine := quiz.NewEngine(cleanDB)
	_, err := DomainPicker(engine, nil, 5, "v1.1", "", "default")
	if err == nil {
		t.Fatal("expected error when no questions exist")
	}
}

// isQuitCmd returns true if the cmd is non-nil. In these handlers
// the only non-nil command returned for quit-producing keys is tea.Quit.
func isQuitCmd(cmd tea.Cmd) bool {
	return cmd != nil
}

// ── Helpers ────────────────────────────────────────────────────

var errTest = &testError{"test error"}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

func containsStr(s, substr string) bool {
	if len(s) < len(substr) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func containsInt(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// newTestDB creates an in-memory SQLite database with the quiz schema applied.
func newTestDB(t testing.TB) *sql.DB {
	t.Helper()

	cleanDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	t.Cleanup(func() { cleanDB.Close() })

	// Apply pragmas and schema
	pragmas := []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA synchronous = NORMAL",
		"PRAGMA foreign_keys = ON",
	}
	for _, p := range pragmas {
		if _, err := cleanDB.Exec(p); err != nil {
			t.Fatalf("pragma %s: %v", p, err)
		}
	}

	// Create tables (reuse the migration logic)
	statements := []string{
		`CREATE TABLE IF NOT EXISTS questions (
			id              TEXT PRIMARY KEY,
			fingerprint     TEXT NOT NULL UNIQUE,
			exam_family     TEXT NOT NULL DEFAULT 'ccna',
			blueprint_ver   TEXT NOT NULL DEFAULT 'v1.1',
			domain          TEXT NOT NULL,
			topic_id        TEXT,
			question_text   TEXT NOT NULL,
			question_type   TEXT NOT NULL DEFAULT 'single'
			                CHECK(question_type IN ('single','multiple','truefalse','fillblank','ordering')),
			choices         TEXT NOT NULL,
			correct_indices TEXT NOT NULL,
			explanation     TEXT NOT NULL DEFAULT '',
			difficulty      TEXT NOT NULL DEFAULT 'medium'
			                CHECK(difficulty IN ('easy','medium','hard')),
			tags            TEXT NOT NULL DEFAULT '[]',
			source          TEXT NOT NULL DEFAULT 'original',
			status          TEXT NOT NULL DEFAULT 'draft'
			                CHECK(status IN ('draft','reviewed','published')),
			ref_id          TEXT,
			times_used      INTEGER NOT NULL DEFAULT 0,
			times_correct   INTEGER NOT NULL DEFAULT 0,
			created_at      TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS quiz_sessions (
			id              TEXT PRIMARY KEY,
			mode            TEXT NOT NULL CHECK(mode IN ('practice','exam','review','flashcard')),
			blueprint_ver   TEXT NOT NULL,
			profile_id      TEXT NOT NULL DEFAULT 'default',
			domains_selected TEXT NOT NULL,
			question_count  INTEGER NOT NULL DEFAULT 0,
			correct_count   INTEGER NOT NULL DEFAULT 0,
			score           REAL NOT NULL DEFAULT 0,
			duration_secs   INTEGER NOT NULL DEFAULT 0,
			started_at      TEXT NOT NULL DEFAULT (datetime('now')),
			completed_at    TEXT,
			status          TEXT NOT NULL DEFAULT 'in_progress'
			                CHECK(status IN ('in_progress','completed','abandoned')),
			resume_state    TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS session_answers (
			id                TEXT PRIMARY KEY,
			session_id        TEXT NOT NULL REFERENCES quiz_sessions(id) ON DELETE CASCADE,
			question_id       TEXT NOT NULL REFERENCES questions(id),
			selected_indices  TEXT NOT NULL,
			is_correct        INTEGER NOT NULL CHECK(is_correct IN (0,1)),
			time_spent_secs   INTEGER NOT NULL DEFAULT 0,
			answered_at       TEXT NOT NULL DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS profile_stats (
			profile_id      TEXT NOT NULL DEFAULT 'default',
			domain          TEXT NOT NULL,
			total_attempted INTEGER NOT NULL DEFAULT 0,
			total_correct   INTEGER NOT NULL DEFAULT 0,
			current_streak  INTEGER NOT NULL DEFAULT 0,
			best_streak     INTEGER NOT NULL DEFAULT 0,
			last_practiced  TEXT,
			PRIMARY KEY (profile_id, domain)
		)`,
	}
	for _, stmt := range statements {
		if _, err := cleanDB.Exec(stmt); err != nil {
			t.Fatalf("create table: %v", err)
		}
	}

	return cleanDB
}

// seedQuestion inserts a single published question for testing.
func seedQuestion(t testing.TB, db *sql.DB, id, domain, choicesJSON, correctIndicesJSON, blueprintVer string) {
	t.Helper()

	choicesParsed := []string{}
	if err := json.Unmarshal([]byte(choicesJSON), &choicesParsed); err != nil {
		t.Fatalf("seed choices: %v", err)
	}

	_, err := db.Exec(`
		INSERT INTO questions (id, fingerprint, domain, question_text, question_type, choices, correct_indices, status, blueprint_ver)
		VALUES (?, ?, ?, ?, 'single', ?, ?, 'published', ?)`,
		id, "fp-"+id, domain, "Test question text?", choicesJSON, correctIndicesJSON, blueprintVer)
	if err != nil {
		t.Fatalf("seed question: %v", err)
	}
}
