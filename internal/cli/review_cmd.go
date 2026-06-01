package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Review previously missed questions",
	Long: `Review questions you answered incorrectly in previous sessions.

Practice mode that focuses exclusively on your weak spots,
with spaced repetition to reinforce knowledge.`,
	Run: func(cmd *cobra.Command, args []string) {
		domains, _ := cmd.Flags().GetString("domains")
		profile, _ := cmd.Flags().GetString("profile")

		fmt.Printf("Review mode — coming in U012\n")
		fmt.Printf("  Domains: %s\n", domains)
		fmt.Printf("  Profile: %s\n", profile)
	},
}

func init() {
	reviewCmd.Flags().StringP("domains", "d", "", "Comma-separated list of domains to review")
	reviewCmd.Flags().StringP("profile", "p", "default", "Profile name")
}
