package cli

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/spf13/cobra"

	"github.com/AskTiba/crucible/internal/db"
)

type scoredQuestion struct {
	ID       string
	Score    int
	OldDiff  string
	NewDiff  string
}

var backfillDiffCmd = &cobra.Command{
	Use:   "backfill-difficulty",
	Short: "Assign difficulty tags (easy/medium/hard) to all questions",
	Long: `Analyse question properties and assign difficulty tags using a
heuristic scoring model. Factors in: question type, number of choices,
number of correct answers, text length, explanation length, and domain.

The score distribution is split into thirds: bottom third → easy,
middle → medium, top third → hard.

With --from-stats, questions with 5+ attempts override the heuristic
based on actual user performance: ≥80% correct → easy, ≤50% → hard.

Idempotent — safe to re-run after new questions are imported.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fromStats, _ := cmd.Flags().GetBool("from-stats")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		n, changes, err := backfillDifficulty(db.DB, fromStats)
		if err != nil {
			return fmt.Errorf("backfill difficulty: %w", err)
		}
		fmt.Printf("Tagged %d questions with difficulty:\n", n)
		fmt.Printf("  easy:   %d\n", changes["easy"])
		fmt.Printf("  medium: %d\n", changes["medium"])
		fmt.Printf("  hard:   %d\n", changes["hard"])
		return nil
	},
}

func init() {
	rootCmd.AddCommand(backfillDiffCmd)
	backfillDiffCmd.Flags().Bool("from-stats", false,
		"Override heuristic with performance stats (requires 5+ attempts per question)")
}

func backfillDifficulty(d *sql.DB, fromStats bool) (int, map[string]int, error) {
	rows, err := d.Query(`
		SELECT id, difficulty, question_type, choices, correct_indices,
		       question_text, COALESCE(explanation, ''), domain
		FROM questions WHERE status = 'published'`)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()

	var questions []scoredQuestion
	for rows.Next() {
		var id, difficulty, qType, choicesStr, correctStr, text, explanation, domain string
		if err := rows.Scan(&id, &difficulty, &qType, &choicesStr, &correctStr, &text, &explanation, &domain); err != nil {
			return 0, nil, err
		}

		var choices []db.Choice
		json.Unmarshal([]byte(choicesStr), &choices)

		var correctIndices []int
		json.Unmarshal([]byte(correctStr), &correctIndices)

		score := scoreQuestion(qType, choices, correctIndices, text, explanation, domain)

		questions = append(questions, scoredQuestion{
			ID:      id,
			Score:   score,
			OldDiff: difficulty,
		})
	}
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}

	if len(questions) == 0 {
		return 0, nil, nil
	}

	thresholds := computeThresholds(questions)

	// Build performance overrides if --from-stats
	perfOverride := make(map[string]string)
	if fromStats {
		pRows, err := d.Query(`
			SELECT id, times_correct, times_used FROM questions
			WHERE status = 'published' AND times_used >= 5`)
		if err != nil {
			return 0, nil, err
		}
		for pRows.Next() {
			var id string
			var correct, used int
			if err := pRows.Scan(&id, &correct, &used); err != nil {
				pRows.Close()
				return 0, nil, err
			}
			rate := float64(correct) / float64(used) * 100
			switch {
			case rate >= 80:
				perfOverride[id] = "easy"
			case rate <= 50:
				perfOverride[id] = "hard"
			default:
				perfOverride[id] = "medium"
			}
		}
		pRows.Close()
	}

	changes := map[string]int{"easy": 0, "medium": 0, "hard": 0}
	tx, err := d.Begin()
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`UPDATE questions SET difficulty = ? WHERE id = ?`)
	if err != nil {
		return 0, nil, err
	}
	defer stmt.Close()

	updated := 0
	for i, q := range questions {
		newDiff := assignDifficulty(q.Score, thresholds)
		if override, ok := perfOverride[q.ID]; ok && override != newDiff {
			newDiff = override
		}
		if newDiff == q.OldDiff {
			continue
		}
		if _, err := stmt.Exec(newDiff, q.ID); err != nil {
			return 0, nil, err
		}
		questions[i].NewDiff = newDiff
		changes[newDiff]++
		updated++
	}

	if err := tx.Commit(); err != nil {
		return 0, nil, err
	}
	return updated, changes, nil
}

// scoreQuestion computes a complexity score (0-100) for a question.
// Higher score = harder question.
func scoreQuestion(qType string, choices []db.Choice, correctIndices []int, text, explanation, domain string) int {
	score := 50

	switch qType {
	case "truefalse":
		score -= 15
	case "single":
		score -= 5
	case "multiple":
		score += 15
	case "ordering":
		score += 20
	case "fillblank":
		score += 10
	}

	nChoices := len(choices)
	switch {
	case nChoices <= 2:
		score -= 5
	case nChoices >= 6:
		score += 5
	case nChoices >= 8:
		score += 10
	}

	nCorrect := len(correctIndices)
	switch {
	case nCorrect == 0:
	case nCorrect == 1:
	case nCorrect == 2:
		score += 10
	default:
		score += 10 + (nCorrect-2)*5
	}

	textLen := len(text)
	switch {
	case textLen > 400:
		score += 10
	case textLen > 200:
		score += 5
	case textLen < 80:
		score -= 5
	}

	explLen := len(explanation)
	switch {
	case explLen > 300:
		score += 10
	case explLen > 100:
		score += 5
	case explLen == 0:
		score -= 5
	}

	switch domain {
	case "Network Fundamentals":
		score -= 5
	case "Subnetting":
		score += 10
	case "Security Fundamentals":
		score += 5
	case "Automation and Programmability":
		score += 5
	case "IP Services":
		score += 3
	case "IP Connectivity":
		score += 3
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score
}

type threshold struct {
	low  int
	high int
}

// computeThresholds splits the sorted scores into three equal buckets.
func computeThresholds(questions []scoredQuestion) threshold {
	scores := make([]int, len(questions))
	for i, q := range questions {
		scores[i] = q.Score
	}
	sort.Ints(scores)

	n := len(scores)
	return threshold{
		low:  scores[n/3],
		high: scores[2*n/3],
	}
}

func assignDifficulty(score int, t threshold) string {
	switch {
	case score < t.low:
		return "easy"
	case score >= t.high:
		return "hard"
	default:
		return "medium"
	}
}
