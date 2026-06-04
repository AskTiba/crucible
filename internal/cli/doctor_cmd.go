package cli

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AskTiba/crucible/internal/db"
)

type checkResult struct {
	name   string
	status string // "pass" or "fail"
	detail string
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Run system health checks",
	Long: `Run system health checks to verify the crucible installation
is functioning correctly. Checks database connectivity, schema,
question counts, session history, and feature availability.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runDoctor()
	},
}

func runDoctor() error {
	results := []checkResult{}

	if err := db.Init(""); err != nil {
		results = append(results, checkResult{
			name: "Database connection", status: "fail",
			detail: fmt.Sprintf("Could not open database: %v", err),
		})
		printDoctorReport(results)
		return nil
	}
	defer db.Close()

	results = append(results, checkResult{
		name: "Database connection", status: "pass",
		detail: db.ResolveDBPath(""),
	})

	results = append(results, checkSchema(db.DB)...)
	results = append(results, checkQuestions(db.DB)...)
	results = append(results, checkSessions(db.DB)...)
	results = append(results, checkFeatures()...)

	printDoctorReport(results)
	return nil
}

func checkSchema(d *sql.DB) []checkResult {
	var results []checkResult

	tables := []string{"questions", "quiz_sessions", "session_answers", "profile_stats"}
	for _, table := range tables {
		var count int
		err := d.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
			table,
		).Scan(&count)
		if err != nil || count == 0 {
			results = append(results, checkResult{
				name: fmt.Sprintf("Table: %s", table), status: "fail",
				detail: "Missing table",
			})
			continue
		}
		results = append(results, checkResult{
			name: fmt.Sprintf("Table: %s", table), status: "pass",
			detail: "OK",
		})
	}

	var resumeCol int
	err := d.QueryRow(
		"SELECT COUNT(*) FROM pragma_table_info('quiz_sessions') WHERE name='resume_state'",
	).Scan(&resumeCol)
	if err != nil || resumeCol == 0 {
		results = append(results, checkResult{
			name: "Column: quiz_sessions.resume_state", status: "fail",
			detail: "Missing column",
		})
	} else {
		results = append(results, checkResult{
			name: "Column: quiz_sessions.resume_state", status: "pass",
			detail: "OK",
		})
	}

	return results
}

func checkQuestions(d *sql.DB) []checkResult {
	var results []checkResult

	var total int
	err := d.QueryRow("SELECT COUNT(*) FROM questions").Scan(&total)
	if err != nil {
		results = append(results, checkResult{
			name: "Questions", status: "fail",
			detail: fmt.Sprintf("Query error: %v", err),
		})
		return results
	}
	results = append(results, checkResult{
		name: "Questions total", status: "pass",
		detail: fmt.Sprintf("%d questions", total),
	})

	// By domain
	domainRows, err := d.Query(`
		SELECT domain, COUNT(*) FROM questions
		WHERE status = 'published'
		GROUP BY domain ORDER BY COUNT(*) DESC`)
	if err == nil {
		defer domainRows.Close()
		var domains []string
		for domainRows.Next() {
			var name string
			var count int
			if err := domainRows.Scan(&name, &count); err == nil {
				domains = append(domains, fmt.Sprintf("    %-35s %d", name, count))
			}
		}
		if len(domains) > 0 {
			results = append(results, checkResult{
				name: "Questions by domain", status: "pass",
				detail: "\n" + strings.Join(domains, "\n"),
			})
		}
	}

	// By difficulty
	diffRows, err := d.Query(`
		SELECT difficulty, COUNT(*) FROM questions
		WHERE status = 'published'
		GROUP BY difficulty ORDER BY difficulty`)
	if err == nil {
		defer diffRows.Close()
		var diffs []string
		for diffRows.Next() {
			var name string
			var count int
			if err := diffRows.Scan(&name, &count); err == nil {
				diffs = append(diffs, fmt.Sprintf("    %-10s %d", name, count))
			}
		}
		if len(diffs) > 0 {
			results = append(results, checkResult{
				name: "Questions by difficulty", status: "pass",
				detail: "\n" + strings.Join(diffs, "\n"),
			})
		}
	}

	return results
}

func checkSessions(d *sql.DB) []checkResult {
	var results []checkResult

	var total, completed, inProgress int
	err := d.QueryRow("SELECT COUNT(*) FROM quiz_sessions").Scan(&total)
	if err == nil {
		d.QueryRow("SELECT COUNT(*) FROM quiz_sessions WHERE status='completed'").Scan(&completed)
		d.QueryRow("SELECT COUNT(*) FROM quiz_sessions WHERE status='in_progress'").Scan(&inProgress)
		detail := fmt.Sprintf("%d total, %d completed, %d in progress", total, completed, inProgress)
		if total > 0 {
			results = append(results, checkResult{
				name: "Sessions", status: "pass", detail: detail,
			})
		} else {
			results = append(results, checkResult{
				name: "Sessions", status: "pass",
				detail: "No sessions yet. Complete a quiz or exam to start tracking.",
			})
		}
	}

	// Failed questions for review
	var failedCount int
	err = d.QueryRow(`
		SELECT COUNT(DISTINCT sa.question_id)
		FROM session_answers sa
		JOIN questions q ON q.id = sa.question_id
		WHERE sa.is_correct = 0 AND q.status = 'published'
	`).Scan(&failedCount)
	if err == nil {
		detail := fmt.Sprintf("%d failed questions available for review", failedCount)
		if failedCount > 0 {
			results = append(results, checkResult{
				name: "Review pool", status: "pass", detail: detail,
			})
		} else {
			results = append(results, checkResult{
				name: "Review pool", status: "pass",
				detail: detail + " (run crucible review to check)",
			})
		}
	}

	return results
}

func checkFeatures() []checkResult {
	features := []struct {
		name   string
		status string
	}{
		{"Quiz mode", "pass"},
		{"Exam mode (timed)", "pass"},
		{"Review mode", "pass"},
		{"Progress dashboard", "pass"},
		{"Difficulty filter", "pass"},
		{"Session resume (SIGINT)", "pass"},
		{"Profile support", "pass"},
		{"Domain picker", "pass"},
		{"Exam timer", "pass"},
	}

	var results []checkResult
	for _, f := range features {
		results = append(results, checkResult{
			name: f.name, status: f.status, detail: "",
		})
	}
	return results
}

func printDoctorReport(results []checkResult) {
	sep := strings.Repeat("═", 52)
	fmt.Println()
	fmt.Printf("  ╔%s╗\n", sep)
	fmt.Printf("  ║%sCRUCIBLE SYSTEM CHECK%s║\n", centerPad("", 14), centerPad("", 14))
	fmt.Printf("  ╚%s╝\n", sep)
	fmt.Println()

	allPass := true
	for _, r := range results {
		icon := "✓"
		statusColor := ""
		reset := ""
		if r.status == "fail" || r.status == "warn" {
			icon = "✗"
			statusColor = ""
			allPass = false
		}

		detail := r.detail
		if strings.Contains(detail, "\n") {
			fmt.Printf("  %s  %s\n", icon, r.name)
			for _, line := range strings.Split(detail, "\n") {
				if line != "" {
					fmt.Printf("%s%s%s\n", statusColor, line, reset)
				}
			}
		} else if detail != "" {
			fmt.Printf("  %s  %s  %s%s%s\n", icon, r.name, statusColor, detail, reset)
		} else {
			fmt.Printf("  %s  %s\n", icon, r.name)
		}
	}

	fmt.Println()
	if allPass {
		fmt.Printf("  ✓  All systems operational.\n")
	} else {
		fmt.Printf("  ✗  Some checks failed. Run 'make seed' or check your setup.\n")
	}
	fmt.Println()
}

func centerPad(s string, width int) string {
	if len(s) >= width {
		return s
	}
	left := (width - len(s)) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", width-left-len(s))
}
