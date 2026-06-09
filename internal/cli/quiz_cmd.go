package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/quiz"
	"github.com/AskTiba/crucible/internal/tui"
)

var quizCmd = &cobra.Command{
	Use:   "quiz",
	Short: "Start a practice quiz session",
	Long: `Start an interactive practice quiz session.

Questions are drawn from the database, shuffled with Fisher-Yates,
and weighted by exam domain percentages. Choose specific domains
or practice across all topics.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		playlistName, _ := cmd.Flags().GetString("playlist")
		domainsStr, _ := cmd.Flags().GetString("domains")
		count, _ := cmd.Flags().GetInt("count")
		version, _ := cmd.Flags().GetString("version")
		difficulty, _ := cmd.Flags().GetString("difficulty")
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)

		if playlistName != "" {
			l, err := engine.GetPlaylist(profile, playlistName)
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

		// Check for resumable session
		if resumeData, err := engine.FindResumableSession(profile); err == nil && resumeData != nil && domainsStr == "" {
			fmt.Print("You have an unfinished session. Resume? (Y/n): ")
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))

			if answer == "" || answer == "y" || answer == "yes" {
				session, question, err := engine.LoadResumedSession(resumeData)
				if err == nil && session != nil {
					model := tui.ResumeModel(engine, session, question, resumeData.TimeSpent, resumeData.CorrectCount, resumeData.TotalCount)
					p := tea.NewProgram(model, tea.WithAltScreen())
					if _, err := p.Run(); err != nil {
						fmt.Fprintf(os.Stderr, "Error: %v\n", err)
						os.Exit(1)
					}
					return nil
				}
			}
		}

		var domains []string
		if domainsStr != "" {
			domains = strings.Split(domainsStr, ",")
		}

		model, err := tui.DomainPicker(engine, domains, count, version, difficulty, profile)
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
	quizCmd.Flags().StringP("profile", "p", "default", "Profile name")
	quizCmd.Flags().String("playlist", "", "Load settings from a saved playlist")
}
