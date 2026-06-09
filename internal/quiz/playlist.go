package quiz

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/google/uuid"
)

// CreatePlaylist saves a new reusable question set.
func (e *Engine) CreatePlaylist(name, profileID string, domains []string, count int, difficulty, blueprintVer string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("playlist name cannot be empty")
	}
	if count < 1 || count > 200 {
		return fmt.Errorf("count must be between 1 and 200")
	}

	domainsJSON, err := json.Marshal(domains)
	if err != nil {
		return fmt.Errorf("marshal domains: %w", err)
	}

	id := uuid.New().String()
	_, err = e.db.Exec(`
		INSERT INTO saved_lists (id, name, profile_id, domains, count, difficulty, blueprint_ver)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, strings.TrimSpace(name), profileID, string(domainsJSON), count, difficulty, blueprintVer)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			return fmt.Errorf("a playlist named %q already exists", name)
		}
		return fmt.Errorf("insert playlist: %w", err)
	}
	return nil
}

// ListPlaylists returns all saved lists for a profile.
func (e *Engine) ListPlaylists(profileID string) ([]db.SavedList, error) {
	rows, err := e.db.Query(
		`SELECT id, name, profile_id, domains, count, difficulty, blueprint_ver, created_at
		 FROM saved_lists WHERE profile_id=? ORDER BY created_at DESC`,
		profileID,
	)
	if err != nil {
		return nil, fmt.Errorf("query playlists: %w", err)
	}
	defer rows.Close()

	var lists []db.SavedList
	for rows.Next() {
		var l db.SavedList
		var domainsJSON string
		if err := rows.Scan(&l.ID, &l.Name, &l.ProfileID, &domainsJSON, &l.Count, &l.Difficulty, &l.BlueprintVer, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan playlist: %w", err)
		}
		if err := json.Unmarshal([]byte(domainsJSON), &l.Domains); err != nil {
			l.Domains = nil
		}
		lists = append(lists, l)
	}
	return lists, nil
}

// GetPlaylist retrieves a saved list by name for the given profile.
func (e *Engine) GetPlaylist(profileID, name string) (*db.SavedList, error) {
	var l db.SavedList
	var domainsJSON string
	err := e.db.QueryRow(
		`SELECT id, name, profile_id, domains, count, difficulty, blueprint_ver, created_at
		 FROM saved_lists WHERE profile_id=? AND name=?`,
		profileID, name,
	).Scan(&l.ID, &l.Name, &l.ProfileID, &domainsJSON, &l.Count, &l.Difficulty, &l.BlueprintVer, &l.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("playlist %q not found", name)
	}
	if err := json.Unmarshal([]byte(domainsJSON), &l.Domains); err != nil {
		l.Domains = nil
	}
	return &l, nil
}

// DeletePlaylist removes a saved list by name for the given profile.
func (e *Engine) DeletePlaylist(profileID, name string) error {
	res, err := e.db.Exec(
		`DELETE FROM saved_lists WHERE profile_id=? AND name=?`,
		profileID, name,
	)
	if err != nil {
		return fmt.Errorf("delete playlist: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("playlist %q not found", name)
	}
	return nil
}
