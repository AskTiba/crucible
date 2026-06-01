package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var quizCmd = &cobra.Command{
	Use:   "quiz",
	Short: "Start a practice quiz session",
	Long: `Start an interactive practice quiz session.

Questions are drawn from the database, shuffled with Fisher-Yates,
and weighted by exam domain percentages. Choose specific domains
or practice across all topics.`,
	Run: func(cmd *cobra.Command, args []string) {
		domains, _ := cmd.Flags().GetString("domains")
		count, _ := cmd.Flags().GetInt("count")
		difficulty, _ := cmd.Flags().GetString("difficulty")
		version, _ := cmd.Flags().GetString("version")

		fmt.Printf("Quiz mode — coming in U007\n")
		fmt.Printf("  Domains:    %s\n", domains)
		fmt.Printf("  Count:      %d\n", count)
		fmt.Printf("  Difficulty: %s\n", difficulty)
		fmt.Printf("  Version:    %s\n", version)
	},
}

func init() {
	quizCmd.Flags().StringP("domains", "d", "", "Comma-separated list of domains to include")
	quizCmd.Flags().IntP("count", "n", 20, "Number of questions (1-200)")
	quizCmd.Flags().String("difficulty", "", "Filter by difficulty (easy, medium, hard)")
	quizCmd.Flags().StringP("version", "v", "v1.1", "Exam blueprint version (v1.1, v2.0)")
}
