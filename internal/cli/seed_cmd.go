package cli

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/yourusername/cisco-quiz/internal/db"
	"github.com/yourusername/cisco-quiz/internal/questions"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Import questions from JSON source files into the database",
	Long: `Import questions from JSON files into the SQLite database.

Scans the questions/sources directory by default, or import a specific file.
Uses SHA-256 fingerprinting to prevent duplicate questions across sources.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		source, _ := cmd.Flags().GetString("source")
		force, _ := cmd.Flags().GetBool("force")

		if source == "" {
			// Default to questions/sources in the project root
			source = "questions/sources"
		}

		absSource, err := filepath.Abs(source)
		if err != nil {
			return fmt.Errorf("resolve source path: %w", err)
		}

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		if err := questions.InitRefCounters(db.DB); err != nil {
			return fmt.Errorf("init ref counters: %w", err)
		}

		result, err := questions.ImportQuestions(db.DB, absSource, force)
		if err != nil {
			return fmt.Errorf("import failed: %w", err)
		}

		fmt.Printf("\nImport complete:\n")
		fmt.Printf("  Total:   %d\n", result.Total)
		fmt.Printf("  New:     %d\n", result.Imported)
		fmt.Printf("  Skipped: %d\n", result.Skipped)
		fmt.Printf("  Errors:  %d\n", result.ErrorCount)
		if len(result.Errors) > 0 {
			fmt.Printf("\nErrors:\n")
			for _, e := range result.Errors {
				fmt.Printf("  - %s\n", e)
			}
		}

		log.Printf("Seed complete: %d imported, %d skipped, %d errors",
			result.Imported, result.Skipped, result.ErrorCount)
		return nil
	},
}

func init() {
	seedCmd.Flags().StringP("source", "s", "", "Path to a specific JSON file or directory to import")
	seedCmd.Flags().Bool("force", false, "Re-import even if duplicate fingerprints exist")
}
