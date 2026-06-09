package quiz

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/AskTiba/crucible/internal/db"
)

func setupPlaylistTestDB(t *testing.T) *Engine {
	t.Helper()
	dbConn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { dbConn.Close() })

	_, err = dbConn.Exec(`
		CREATE TABLE saved_lists (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			profile_id TEXT NOT NULL DEFAULT 'default',
			domains TEXT NOT NULL DEFAULT '[]',
			count INTEGER NOT NULL DEFAULT 20,
			difficulty TEXT NOT NULL DEFAULT '',
			blueprint_ver TEXT NOT NULL DEFAULT 'v1.1',
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			UNIQUE (profile_id, name)
		)`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}

	return NewEngine(dbConn)
}

func TestCreatePlaylist(t *testing.T) {
	engine := setupPlaylistTestDB(t)

	err := engine.CreatePlaylist("subnet-practice", "default", []string{"Subnetting"}, 10, "medium", "v1.1")
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Duplicate name
	err = engine.CreatePlaylist("subnet-practice", "default", nil, 5, "", "v1.1")
	if err == nil {
		t.Fatal("expected error for duplicate name")
	}
}

func TestCreatePlaylist_emptyName(t *testing.T) {
	engine := setupPlaylistTestDB(t)
	err := engine.CreatePlaylist("  ", "default", nil, 10, "", "v1.1")
	if err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestCreatePlaylist_invalidCount(t *testing.T) {
	engine := setupPlaylistTestDB(t)
	err := engine.CreatePlaylist("bad", "default", nil, 0, "", "v1.1")
	if err == nil {
		t.Fatal("expected error for count=0")
	}
	err = engine.CreatePlaylist("bad2", "default", nil, 201, "", "v1.1")
	if err == nil {
		t.Fatal("expected error for count=201")
	}
}

func TestListPlaylists(t *testing.T) {
	engine := setupPlaylistTestDB(t)

	lists, err := engine.ListPlaylists("default")
	if err != nil {
		t.Fatalf("list empty: %v", err)
	}
	if len(lists) != 0 {
		t.Fatalf("expected empty, got %d", len(lists))
	}

	engine.CreatePlaylist("a", "default", nil, 10, "", "v1.1")
	engine.CreatePlaylist("b", "default", []string{"Subnetting"}, 20, "hard", "v2.0")

	lists, err = engine.ListPlaylists("default")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(lists) != 2 {
		t.Fatalf("expected 2, got %d", len(lists))
	}
}

func TestGetPlaylist(t *testing.T) {
	engine := setupPlaylistTestDB(t)
	engine.CreatePlaylist("test-list", "default", []string{"Subnetting", "IP Connectivity"}, 15, "easy", "v2.0")

	l, err := engine.GetPlaylist("default", "test-list")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if l.Name != "test-list" {
		t.Errorf("name = %q, want test-list", l.Name)
	}
	if l.Count != 15 {
		t.Errorf("count = %d, want 15", l.Count)
	}
	if l.Difficulty != "easy" {
		t.Errorf("difficulty = %q, want easy", l.Difficulty)
	}
	if l.BlueprintVer != "v2.0" {
		t.Errorf("version = %q, want v2.0", l.BlueprintVer)
	}
	if len(l.Domains) != 2 || l.Domains[0] != "Subnetting" {
		t.Errorf("domains = %v, want [Subnetting IP Connectivity]", l.Domains)
	}

	// Missing
	_, err = engine.GetPlaylist("default", "nope")
	if err == nil {
		t.Fatal("expected error for missing playlist")
	}
}

func TestGetPlaylist_otherProfile(t *testing.T) {
	engine := setupPlaylistTestDB(t)
	engine.CreatePlaylist("mine", "alice", nil, 10, "", "v1.1")

	// Bob shouldn't see Alice's
	_, err := engine.GetPlaylist("bob", "mine")
	if err == nil {
		t.Fatal("expected error for cross-profile access")
	}
}

func TestDeletePlaylist(t *testing.T) {
	engine := setupPlaylistTestDB(t)
	engine.CreatePlaylist("delete-me", "default", nil, 5, "", "v1.1")

	err := engine.DeletePlaylist("default", "delete-me")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}

	// Deleted list should not be found
	_, err = engine.GetPlaylist("default", "delete-me")
	if err == nil {
		t.Fatal("expected error after delete")
	}

	// Already deleted
	err = engine.DeletePlaylist("default", "delete-me")
	if err == nil {
		t.Fatal("expected error for double delete")
	}
}

func TestSavedListStruct(t *testing.T) {
	l := db.SavedList{
		Name:         "test",
		ProfileID:    "user1",
		Domains:      []string{"A", "B"},
		Count:        30,
		Difficulty:   "hard",
		BlueprintVer: "v2.0",
	}
	if l.Name != "test" {
		t.Errorf("Name field not set correctly")
	}
	if len(l.Domains) != 2 {
		t.Errorf("Domains field not set correctly")
	}
}
