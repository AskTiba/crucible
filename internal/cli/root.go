package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "crucible",
	Short: "Premium CLI quiz game for Cisco certification exam prep",
	Long: `crucible — a premium CLI quiz game for Cisco certification exam prep.

Transformation through challenge. Supports CCNA (v1.1 and v2.0),
with planned support for CCNP and CCST. Interactive TUI with
domain-weighted questions, exam simulation, progress tracking,
and spaced repetition.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(quizCmd)
	rootCmd.AddCommand(examCmd)
	rootCmd.AddCommand(progressCmd)
	rootCmd.AddCommand(reviewCmd)
	rootCmd.AddCommand(seedCmd)
	rootCmd.AddCommand(backfillRefIDCmd)
}
