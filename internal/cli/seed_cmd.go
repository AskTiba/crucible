package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Import questions from JSON source files into the database",
	Long: `Import questions from JSON files into the SQLite database.

Scans the questions/sources directory by default, or import a specific file.
Uses SHA-256 fingerprinting to prevent duplicate questions across sources.`,
	Run: func(cmd *cobra.Command, args []string) {
		source, _ := cmd.Flags().GetString("source")
		force, _ := cmd.Flags().GetBool("force")

		fmt.Printf("Question seed — coming in U005\n")
		fmt.Printf("  Source: %s\n", source)
		fmt.Printf("  Force:  %t\n", force)
	},
}

func init() {
	seedCmd.Flags().StringP("source", "s", "", "Path to a specific JSON file to import")
	seedCmd.Flags().Bool("force", false, "Re-import even if duplicate fingerprints exist")
}
