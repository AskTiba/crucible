package quiz

import (
	"encoding/csv"
	"fmt"
	"strings"
)

// ExportSessionsCSV returns session history as CSV data.
func (e *Engine) ExportSessionsCSV(profileID string) (string, error) {
	rows, err := e.db.Query(`
		SELECT id, mode, profile_id, question_count, correct_count,
		       score, duration_secs, started_at, completed_at, status
		FROM quiz_sessions
		WHERE profile_id=?
		ORDER BY started_at DESC`, profileID)
	if err != nil {
		return "", fmt.Errorf("query sessions: %w", err)
	}
	defer rows.Close()

	var buf strings.Builder
	w := csv.NewWriter(&buf)
	w.Write([]string{"id", "mode", "profile", "questions", "correct",
		"score", "duration_secs", "started_at", "completed_at", "status"})

	for rows.Next() {
		var id, mode, profile, started, completed, status string
		var qCount, cCount, dur int
		var score float64
		var completedPtr *string
		if err := rows.Scan(&id, &mode, &profile, &qCount, &cCount, &score, &dur, &started, &completedPtr, &status); err != nil {
			return "", fmt.Errorf("scan session: %w", err)
		}
		completed = ""
		if completedPtr != nil {
			completed = *completedPtr
		}
		w.Write([]string{id, mode, profile,
			fmt.Sprintf("%d", qCount), fmt.Sprintf("%d", cCount),
			fmt.Sprintf("%.1f", score), fmt.Sprintf("%d", dur),
			started, completed, status})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", fmt.Errorf("csv write: %w", err)
	}
	return buf.String(), nil
}

// ExportStatsCSV returns per-domain stats as CSV data.
func (e *Engine) ExportStatsCSV(profileID string) (string, error) {
	rows, err := e.db.Query(`
		SELECT profile_id, domain, total_attempted, total_correct,
		       current_streak, best_streak, COALESCE(last_practiced, '')
		FROM profile_stats
		WHERE profile_id=?
		ORDER BY total_attempted DESC`, profileID)
	if err != nil {
		return "", fmt.Errorf("query stats: %w", err)
	}
	defer rows.Close()

	var buf strings.Builder
	w := csv.NewWriter(&buf)
	w.Write([]string{"profile", "domain", "attempted", "correct",
		"accuracy_pct", "current_streak", "best_streak", "last_practiced"})

	for rows.Next() {
		var profile, domain, lastPracticed string
		var attempted, correct, streak, best int
		if err := rows.Scan(&profile, &domain, &attempted, &correct, &streak, &best, &lastPracticed); err != nil {
			return "", fmt.Errorf("scan stats: %w", err)
		}
		acc := 0.0
		if attempted > 0 {
			acc = float64(correct) / float64(attempted) * 100
		}
		w.Write([]string{profile, domain,
			fmt.Sprintf("%d", attempted), fmt.Sprintf("%d", correct),
			fmt.Sprintf("%.1f", acc),
			fmt.Sprintf("%d", streak), fmt.Sprintf("%d", best),
			lastPracticed})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", fmt.Errorf("csv write: %w", err)
	}
	return buf.String(), nil
}
