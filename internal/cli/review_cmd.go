package cli

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/quiz"
	"github.com/AskTiba/crucible/internal/tui"
)

var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Review previously missed questions",
	Long: `Review questions you answered incorrectly in previous sessions.

Shows deduplicated failed questions ordered by most recent failure.
Answers are tracked — getting one right removes it from the review pool.

Use --srs for spaced-repetition scheduling: shows questions due for
review, ordered by next review date. After each answer the SM-2
algorithm updates the review schedule.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		domainsStr, _ := cmd.Flags().GetString("domains")
		profile, _ := cmd.Flags().GetString("profile")
		difficulty, _ := cmd.Flags().GetString("difficulty")
		srsMode, _ := cmd.Flags().GetBool("srs")
		count, _ := cmd.Flags().GetInt("count")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)

		var domains []string
		if domainsStr != "" {
			domains = strings.Split(domainsStr, ",")
		}

		model, err := tui.NewReviewModel(engine, domains, profile, difficulty, srsMode, count)
		if err != nil {
			return fmt.Errorf("init review: %w", err)
		}

		p := tea.NewProgram(model, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		return nil
	},
}

func init() {
	reviewCmd.Flags().StringP("domains", "d", "", "Comma-separated list of domains to review")
	reviewCmd.Flags().StringP("profile", "p", "default", "Profile name")
	reviewCmd.Flags().String("difficulty", "", "Filter by difficulty (easy, medium, hard)")
	reviewCmd.Flags().Bool("srs", false, "Spaced-repetition mode (show due cards)")
	reviewCmd.Flags().IntP("count", "n", 20, "Number of cards (only with --srs)")
}
