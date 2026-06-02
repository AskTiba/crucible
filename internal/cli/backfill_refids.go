package cli

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/spf13/cobra"

	"github.com/yourusername/cisco-quiz/internal/db"
)

var backfillRefIDCmd = &cobra.Command{
	Use:   "backfill-refids",
	Short: "Assign ref_id to questions missing one",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := db.Init(""); err != nil {
			return fmt.Errorf("db init: %w", err)
		}
		defer db.Close()

		count, err := backfillRefIDs(db.DB)
		if err != nil {
			return fmt.Errorf("backfill: %w", err)
		}
		fmt.Printf("Backfilled %d questions with ref_ids\n", count)
		return nil
	},
}

func backfillRefIDs(d *sql.DB) (int, error) {
	// Get questions grouped by domain, ordered by created_at
	rows, err := d.Query(`
		SELECT id, domain FROM questions WHERE ref_id IS NULL ORDER BY domain, created_at`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type q struct{ id, domain string }
	var questions []q
	for rows.Next() {
		var id, domain string
		if err := rows.Scan(&id, &domain); err != nil {
			return 0, err
		}
		questions = append(questions, q{id, domain})
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	// Per-domain counter
	counters := make(map[string]int)

	tx, err := d.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	prefixes := make(map[string]string)
	for domain, prefix := range db.DomainPrefix {
		prefixes[domain] = prefix
	}

	// Get existing max ref_id numbers per domain
	refRows, err := tx.Query(`SELECT domain, MAX(CAST(SUBSTR(ref_id, 5) AS INTEGER)) FROM questions WHERE ref_id IS NOT NULL GROUP BY domain`)
	if err != nil {
		return 0, err
	}
	for refRows.Next() {
		var domain string
		var maxID sql.NullInt64
		if err := refRows.Scan(&domain, &maxID); err == nil && maxID.Valid {
			counters[domain] = int(maxID.Int64)
		}
	}
	refRows.Close()

	stmt, err := tx.Prepare(`UPDATE questions SET ref_id = ? WHERE id = ?`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	updated := 0
	for _, q := range questions {
		prefix, ok := prefixes[q.domain]
		if !ok {
			prefix = "GEN"
		}
		counters[q.domain]++
		refID := fmt.Sprintf("%s-%03d", prefix, counters[q.domain])
		result, err := stmt.Exec(refID, q.id)
		if err != nil {
			log.Printf("backfill %s: %v", q.id, err)
			continue
		}
		n, _ := result.RowsAffected()
		updated += int(n)
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return updated, nil
}
