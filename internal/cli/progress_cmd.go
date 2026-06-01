package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var progressCmd = &cobra.Command{
	Use:   "progress",
	Short: "View your study progress and statistics",
	Long: `View your study history, per-domain accuracy, streaks,
and weak-spot analysis across all quiz sessions.`,
	Run: func(cmd *cobra.Command, args []string) {
		profile, _ := cmd.Flags().GetString("profile")

		fmt.Printf("Progress tracking — coming in U010\n")
		fmt.Printf("  Profile: %s\n", profile)
	},
}

func init() {
	progressCmd.Flags().StringP("profile", "p", "default", "Profile name")
}
