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

var examCmd = &cobra.Command{
	Use:   "exam",
	Short: "Start a full exam simulation",
	Long: `Start a timed exam simulation that mirrors the real CCNA exam.

120 minutes, 102 questions weighted by domain percentage,
with a passing threshold of 825/1000 (82.5%).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		playlistName, _ := cmd.Flags().GetString("playlist")
		domainsStr, _ := cmd.Flags().GetString("domains")
		count, _ := cmd.Flags().GetInt("count")
		version, _ := cmd.Flags().GetString("version")
		minutes, _ := cmd.Flags().GetInt("time")
		difficulty, _ := cmd.Flags().GetString("difficulty")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)

		if playlistName != "" {
			l, err := engine.GetPlaylist("default", playlistName)
			if err != nil {
				return err
			}
			if domainsStr == "" && len(l.Domains) > 0 {
				domainsStr = strings.Join(l.Domains, ",")
			}
			if difficulty == "" && l.Difficulty != "" {
				difficulty = l.Difficulty
			}
			if version == "v1.1" && l.BlueprintVer != "" {
				version = l.BlueprintVer
			}
		}

		var domains []string
		if domainsStr != "" {
			domains = strings.Split(domainsStr, ",")
		}

		model, err := tui.NewExamModel(engine, domains, count, version, minutes, difficulty)
		if err != nil {
			return fmt.Errorf("init exam: %w", err)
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
	examCmd.Flags().StringP("domains", "d", "", "Comma-separated list of domains (default: all)")
	examCmd.Flags().IntP("count", "n", 102, "Number of questions (1-200)")
	examCmd.Flags().String("difficulty", "", "Filter by difficulty (easy, medium, hard)")
	examCmd.Flags().StringP("version", "v", "v1.1", "Exam blueprint version (v1.1, v2.0)")
	examCmd.Flags().IntP("time", "t", 120, "Time limit in minutes")
	examCmd.Flags().String("playlist", "", "Load settings from a saved playlist")
}
