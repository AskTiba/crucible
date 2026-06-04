package cli

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/spf13/cobra"

	"github.com/AskTiba/crucible/internal/db"
)

var v1ToV2Domain = map[string]string{
	"Network Fundamentals":           "Network Infrastructure and Connectivity",
	"Network Access":                 "Switching and Network Access",
	"IP Connectivity":                "IP Routing",
	"IP Services":                    "Network Services and Security",
	"Security Fundamentals":          "Network Services and Security",
	"Automation and Programmability": "AI, Network Operations and Management",
	"Subnetting":                     "IP Routing",
}

var backfillBlueprintCmd = &cobra.Command{
	Use:   "backfill-blueprint",
	Short: "Duplicate v1.1 questions as v2.0 with mapped domains",
	Long: `Create v2.0 blueprint entries for all published v1.1 questions.

Each v1.1 question is duplicated with blueprint_ver = 'v2.0' and its
domain mapped to the v2.0 domain scheme:

  Network Fundamentals          → Network Infrastructure and Connectivity
  Network Access                → Switching and Network Access
  IP Connectivity               → IP Routing
  Security Fundamentals         → Network Services and Security
  IP Services                   → Network Services and Security
  Automation and Programmability → AI, Network Operations and Management
  Subnetting                    → IP Routing

Idempotent — skips questions that already have a v2.0 counterpart.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		created, skipped, err := backfillBlueprint(db.DB)
		if err != nil {
			return fmt.Errorf("backfill blueprint: %w", err)
		}
		fmt.Printf("v2.0 blueprint backfill complete:\n")
		fmt.Printf("  created: %d\n", created)
		fmt.Printf("  skipped: %d (already exist)\n", skipped)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(backfillBlueprintCmd)
}

type v1Question struct {
	ID, Fingerprint, ExamFamily, Domain string
	TopicID                             sql.NullString
	QuestionText, QType, Choices        string
	CorrectIndices, Explanation         string
	Difficulty, Tags, Source, Status    string
	RefID                               sql.NullString
	TimesUsed, TimesCorrect             int
}

func backfillBlueprint(d *sql.DB) (int, int, error) {
	rows, err := d.Query(`
		SELECT id, fingerprint, exam_family, domain, topic_id,
		       question_text, question_type, choices, correct_indices,
		       explanation, difficulty, tags, source, status,
		       ref_id, times_used, times_correct
		FROM questions
		WHERE status = 'published' AND blueprint_ver = 'v1.1'
		ORDER BY id`)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()

	var questions []v1Question
	for rows.Next() {
		var q v1Question
		if err := rows.Scan(
			&q.ID, &q.Fingerprint, &q.ExamFamily, &q.Domain, &q.TopicID,
			&q.QuestionText, &q.QType, &q.Choices, &q.CorrectIndices,
			&q.Explanation, &q.Difficulty, &q.Tags, &q.Source, &q.Status,
			&q.RefID, &q.TimesUsed, &q.TimesCorrect,
		); err != nil {
			return 0, 0, err
		}
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return 0, 0, err
	}

	// Build set of existing v2.0 fingerprints for idempotency
	existing := make(map[string]bool)
	vRows, err := d.Query(`SELECT fingerprint FROM questions WHERE blueprint_ver = 'v2.0'`)
	if err != nil {
		return 0, 0, err
	}
	for vRows.Next() {
		var fp string
		if err := vRows.Scan(&fp); err != nil {
			vRows.Close()
			return 0, 0, err
		}
		existing[fp] = true
	}
	vRows.Close()

	tx, err := d.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO questions (
			id, fingerprint, exam_family, blueprint_ver, domain, topic_id,
			question_text, question_type, choices, correct_indices,
			explanation, difficulty, tags, source, status,
			ref_id, times_used, times_correct
		) VALUES (?, ?, ?, 'v2.0', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0)`)
	if err != nil {
		return 0, 0, err
	}
	defer stmt.Close()

	created := 0
	skipped := 0

	for _, q := range questions {
		v2Domain, ok := v1ToV2Domain[q.Domain]
		if !ok {
			skipped++
			continue
		}

		fp := q.Fingerprint + "_v2"
		if existing[fp] {
			skipped++
			continue
		}

		var topicID any
		if q.TopicID.Valid {
			topicID = q.TopicID.String
		} else {
			topicID = nil
		}

		var refID any
		if q.RefID.Valid {
			refID = q.RefID.String
		} else {
			refID = nil
		}

		_, err := stmt.Exec(
			uuid.New().String(),
			fp,
			q.ExamFamily,
			v2Domain,
			topicID,
			q.QuestionText,
			q.QType,
			q.Choices,
			q.CorrectIndices,
			q.Explanation,
			q.Difficulty,
			q.Tags,
			q.Source,
			q.Status,
			refID,
		)
		if err != nil {
			return 0, 0, fmt.Errorf("insert v2.0 for %s: %w", q.ID, err)
		}
		created++
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}

	return created, skipped, nil
}
