package quiz

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func setupAchievementsTestDB(t *testing.T) *Engine {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	statements := []string{
		`CREATE TABLE achievements (
			profile_id TEXT NOT NULL,
			badge_id TEXT NOT NULL,
			unlocked_at TEXT NOT NULL DEFAULT '',
			progress_current INTEGER NOT NULL DEFAULT 0,
			progress_max INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (profile_id, badge_id)
		)`,
		`CREATE TABLE quiz_sessions (
			id TEXT PRIMARY KEY,
			mode TEXT NOT NULL,
			profile_id TEXT NOT NULL DEFAULT 'default',
			question_count INTEGER NOT NULL DEFAULT 0,
			correct_count INTEGER NOT NULL DEFAULT 0,
			duration_secs INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'completed',
			blueprint_ver TEXT NOT NULL DEFAULT 'v1.1',
			domains_selected TEXT NOT NULL DEFAULT '[]',
			started_at TEXT NOT NULL DEFAULT (datetime('now')),
			score REAL NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE profile_stats (
			profile_id TEXT NOT NULL DEFAULT 'default',
			domain TEXT NOT NULL,
			total_attempted INTEGER NOT NULL DEFAULT 0,
			total_correct INTEGER NOT NULL DEFAULT 0,
			current_streak INTEGER NOT NULL DEFAULT 0,
			best_streak INTEGER NOT NULL DEFAULT 0,
			last_practiced TEXT,
			PRIMARY KEY (profile_id, domain)
		)`,
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("create table: %v", err)
		}
	}

	return NewEngine(db)
}

func addSession(t *testing.T, engine *Engine, id string, mode string, qCount, cCount, dur int) {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := engine.db.Exec(
		`INSERT INTO quiz_sessions (id, mode, profile_id, question_count, correct_count, duration_secs, status, started_at)
		 VALUES (?, ?, 'default', ?, ?, ?, 'completed', ?)`,
		id, mode, qCount, cCount, dur, now)
	if err != nil {
		t.Fatalf("insert session: %v", err)
	}
}

func addProfileStats(t *testing.T, engine *Engine, domain string, attempted, correct, streak, best int) {
	t.Helper()
	_, err := engine.db.Exec(
		`INSERT INTO profile_stats (profile_id, domain, total_attempted, total_correct, current_streak, best_streak)
		 VALUES ('default', ?, ?, ?, ?, ?)`,
		domain, attempted, correct, streak, best)
	if err != nil {
		t.Fatalf("insert stats: %v", err)
	}
}

func TestAchievements_FirstSession(t *testing.T) {
	engine := setupAchievementsTestDB(t)

	// No sessions yet — not earned
	unlocked, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(unlocked) != 0 {
		t.Errorf("expected 0 unlocks, got %v", unlocked)
	}

	// Add a completed session
	addSession(t, engine, "s1", "practice", 10, 8, 300)

	unlocked, err = engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(unlocked) != 1 || unlocked[0] != BadgeFirstSession {
		t.Errorf("expected First Session unlock, got %v", unlocked)
	}

	// Second call — no new unlocks
	unlocked, err = engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(unlocked) != 0 {
		t.Errorf("expected 0 new unlocks, got %v", unlocked)
	}
}

func TestAchievements_Centurion(t *testing.T) {
	engine := setupAchievementsTestDB(t)
	addProfileStats(t, engine, "Networking", 40, 30, 5, 5)
	addProfileStats(t, engine, "Security", 40, 30, 3, 3)

	unlocked, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(unlocked) != 0 {
		t.Errorf("expected 0 unlocks at 80 questions, got %v", unlocked)
	}

	addProfileStats(t, engine, "Automation", 30, 20, 2, 2) // total = 110
	unlocked, err = engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	found := false
	for _, id := range unlocked {
		if id == BadgeCenturion {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected Centurion unlock, got %v", unlocked)
	}
}

func TestAchievements_HotStreak(t *testing.T) {
	engine := setupAchievementsTestDB(t)
	addProfileStats(t, engine, "Networking", 20, 18, 8, 8)

	unlocked, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	for _, id := range unlocked {
		if id == BadgeHotStreak {
			t.Errorf("HotStreak should not unlock at streak 8")
		}
	}

	addProfileStats(t, engine, "Security", 15, 14, 12, 12)
	unlocked, err = engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	found := false
	for _, id := range unlocked {
		if id == BadgeHotStreak {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected HotStreak unlock at best streak 12, got %v", unlocked)
	}
}

func TestAchievements_JackOfAll(t *testing.T) {
	engine := setupAchievementsTestDB(t)
	domains := []string{"Networking", "Security", "Automation", "IP Connectivity",
		"Network Access", "IP Services", "Subnetting", "Network Fundamentals",
		"Network Infrastructure", "Switching", "IP Routing", "AI"}

	// Add domains one by one; check after 11 (should still be locked)
	for i, d := range domains {
		addProfileStats(t, engine, d, 5, 3, 1, 1)
		if i == 10 {
			unlocked, err := engine.CheckAndLogAchievements("default")
			if err != nil {
				t.Fatalf("check after 11 domains: %v", err)
			}
			for _, id := range unlocked {
				if id == BadgeJackOfAll {
					t.Fatalf("JackOfAll should need 12 domains, had 11")
				}
			}
		}
	}

	// All 12 domains — should unlock
	unlocked, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check after 12 domains: %v", err)
	}
	found := false
	for _, id := range unlocked {
		if id == BadgeJackOfAll {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected JackOfAll unlock with 12 domains, got %v", unlocked)
	}
}

func TestAchievements_IronWill(t *testing.T) {
	engine := setupAchievementsTestDB(t)
	addSession(t, engine, "s1", "exam", 50, 40, 1200)

	unlocked, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	for _, id := range unlocked {
		if id == BadgeIronWill {
			t.Errorf("IronWill should not unlock at 50 questions")
		}
	}

	addSession(t, engine, "s2", "exam", 100, 85, 2400)
	unlocked, err = engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	found := false
	for _, id := range unlocked {
		if id == BadgeIronWill {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected IronWill unlock for 100-question exam, got %v", unlocked)
	}
}

func TestAchievements_Perfectionist(t *testing.T) {
	engine := setupAchievementsTestDB(t)

	// Less than 10 questions — should not count
	addSession(t, engine, "s1", "practice", 5, 5, 100)
	unlocked, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	for _, id := range unlocked {
		if id == BadgePerfectionist {
			t.Errorf("Perfectionist should not unlock for <10 question session")
		}
	}

	// Perfect 10-question session
	addSession(t, engine, "s2", "practice", 10, 10, 200)
	unlocked, err = engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	found := false
	for _, id := range unlocked {
		if id == BadgePerfectionist {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected Perfectionist unlock for perfect 10-question session, got %v", unlocked)
	}
}

func TestAchievements_Scholar(t *testing.T) {
	engine := setupAchievementsTestDB(t)
	addSession(t, engine, "s1", "practice", 10, 8, 7200) // 2 hours

	unlocked, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	for _, id := range unlocked {
		if id == BadgeScholar {
			t.Errorf("Scholar should not unlock at 2 hours")
		}
	}

	addSession(t, engine, "s2", "practice", 10, 8, 10800) // total 5 hours
	unlocked, err = engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	found := false
	for _, id := range unlocked {
		if id == BadgeScholar {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected Scholar unlock at 5 hours, got %v", unlocked)
	}
}

func TestAchievements_Marathon(t *testing.T) {
	engine := setupAchievementsTestDB(t)
	for i := 0; i < 9; i++ {
		addSession(t, engine, fmt.Sprintf("s%d", i), "practice", 10, 5, 100)
	}
	unlocked, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	for _, id := range unlocked {
		if id == BadgeMarathon {
			t.Errorf("Marathon should not unlock at 9 sessions")
		}
	}

	addSession(t, engine, "s9", "practice", 10, 5, 100)
	unlocked, err = engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	found := false
	for _, id := range unlocked {
		if id == BadgeMarathon {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected Marathon unlock at 10 sessions, got %v", unlocked)
	}
}

func TestAchievements_GetAndProgress(t *testing.T) {
	engine := setupAchievementsTestDB(t)

	// Add partial progress
	addProfileStats(t, engine, "Networking", 30, 20, 5, 5)
	addProfileStats(t, engine, "Security", 30, 25, 3, 3)
	// total attempted = 60

	_, err := engine.CheckAndLogAchievements("default")
	if err != nil {
		t.Fatalf("check: %v", err)
	}

	rows, err := engine.GetAchievements("default")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if len(rows) != len(BadgeList) {
		t.Errorf("expected %d rows, got %d", len(BadgeList), len(rows))
	}

	// Centurion should show progress 60/100
	for _, r := range rows {
		if r.BadgeID == BadgeCenturion {
			if r.ProgressCurrent != 60 {
				t.Errorf("Centurion progress: got %d, want 60", r.ProgressCurrent)
			}
			if r.ProgressMax != 100 {
				t.Errorf("Centurion max: got %d, want 100", r.ProgressMax)
			}
		}
	}
}
