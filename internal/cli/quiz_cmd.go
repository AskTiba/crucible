package cli

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/yourusername/cisco-quiz/internal/db"
	"github.com/yourusername/cisco-quiz/internal/quiz"
	"github.com/yourusername/cisco-quiz/internal/tui"
)

var quizCmd = &cobra.Command{
	Use:   "quiz",
	Short: "Start a practice quiz session",
	Long: `Start an interactive practice quiz session.

Questions are drawn from the database, shuffled with Fisher-Yates,
and weighted by exam domain percentages. Choose specific domains
or practice across all topics.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		domainsStr, _ := cmd.Flags().GetString("domains")
		count, _ := cmd.Flags().GetInt("count")
		version, _ := cmd.Flags().GetString("version")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)

		var domains []string
		if domainsStr != "" {
			domains = strings.Split(domainsStr, ",")
		}

		session, err := engine.StartSession("practice", version, "default", domains, count)
		if err != nil {
			return fmt.Errorf("start session: %w", err)
		}

		model, err := tui.New(engine, session)
		if err != nil {
			return fmt.Errorf("init TUI: %w", err)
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
	quizCmd.Flags().StringP("domains", "d", "", "Comma-separated list of domains to include")
	quizCmd.Flags().IntP("count", "n", 20, "Number of questions (1-200)")
	quizCmd.Flags().String("difficulty", "", "Filter by difficulty (easy, medium, hard)")
	quizCmd.Flags().StringP("version", "v", "v1.1", "Exam blueprint version (v1.1, v2.0)")
}
