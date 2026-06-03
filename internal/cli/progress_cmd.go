package cli

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/yourusername/crucible/internal/db"
	"github.com/yourusername/crucible/internal/quiz"
	"github.com/yourusername/crucible/internal/tui"
)

var progressCmd = &cobra.Command{
	Use:   "progress",
	Short: "View your study progress and statistics",
	Long: `View your study history, per-domain accuracy, streaks,
and weak-spot analysis across all quiz sessions.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)

		model, err := tui.NewProgressModel(engine, profile)
		if err != nil {
			return fmt.Errorf("init progress: %w", err)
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
	progressCmd.Flags().StringP("profile", "p", "default", "Profile name")
}
