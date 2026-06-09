package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/quiz"
)

func init() {
	exportSessionsCmd.Flags().StringP("profile", "p", "default", "Profile name")
	exportStatsCmd.Flags().StringP("profile", "p", "default", "Profile name")
	exportCmd.AddCommand(exportSessionsCmd)
	exportCmd.AddCommand(exportStatsCmd)
	rootCmd.AddCommand(exportCmd)
}

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export study data as CSV",
	Long: `Export session history or per-domain stats as CSV to stdout.
Pipe to a file to save: crucible export sessions > sessions.csv`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var exportSessionsCmd = &cobra.Command{
	Use:   "sessions",
	Short: "Export session history as CSV",
	RunE: func(cmd *cobra.Command, args []string) error {
		profile, _ := cmd.Flags().GetString("profile")
		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)
		csv, err := engine.ExportSessionsCSV(profile)
		if err != nil {
			return err
		}
		os.Stdout.WriteString(csv)
		return nil
	},
}

var exportStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Export per-domain stats as CSV",
	RunE: func(cmd *cobra.Command, args []string) error {
		profile, _ := cmd.Flags().GetString("profile")
		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)
		csv, err := engine.ExportStatsCSV(profile)
		if err != nil {
			return err
		}
		os.Stdout.WriteString(csv)
		return nil
	},
}
