package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var examCmd = &cobra.Command{
	Use:   "exam",
	Short: "Start a full exam simulation",
	Long: `Start a timed exam simulation that mirrors the real CCNA exam.

120 minutes, ~102 questions weighted by domain percentage,
with a passing threshold of 825/1000.`,
	Run: func(cmd *cobra.Command, args []string) {
		version, _ := cmd.Flags().GetString("version")
		minutes, _ := cmd.Flags().GetInt("time")

		fmt.Printf("Exam simulation — coming in U011\n")
		fmt.Printf("  Version: %s\n", version)
		fmt.Printf("  Duration: %d minutes\n", minutes)
	},
}

func init() {
	examCmd.Flags().StringP("version", "v", "v1.1", "Exam blueprint version")
	examCmd.Flags().IntP("time", "t", 120, "Time limit in minutes")
}
