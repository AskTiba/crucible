package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/quiz"
)

func init() {
	badgesCmd.Flags().StringP("profile", "p", "default", "Profile name")
	rootCmd.AddCommand(badgesCmd)
}

var badgesCmd = &cobra.Command{
	Use:   "badges",
	Short: "View your earned achievements and badges",
	Long: `View all achievements and badges you have earned across
your study sessions. Shows progress toward locked badges.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)
		achievements, err := engine.GetAchievements(profile)
		if err != nil {
			return fmt.Errorf("get achievements: %w", err)
		}

		printBadges(achievements)
		return nil
	},
}

func printBadges(rows []quiz.AchievementRow) {
	innerWidth := 52
	sep := strings.Repeat("─", innerWidth)
	title := "ACHIEVEMENTS"
	pad := (innerWidth - len(title)) / 2
	fmt.Println()
	fmt.Printf("  ╔%s╗\n", sep)
	fmt.Printf("  ║%s%s%s║\n", strings.Repeat(" ", pad), title, strings.Repeat(" ", innerWidth-pad-len(title)))
	fmt.Printf("  ╚%s╝\n", sep)
	fmt.Println()

	unlocked := 0
	for _, r := range rows {
		badge := findBadgeByID(r.BadgeID)
		if badge == nil || r.UnlockedAt.IsZero() {
			continue
		}
		unlocked++
	}

	allCount := len(quiz.BadgeList)
	fmt.Printf("  %d / %d badges earned\n\n", unlocked, allCount)

	for _, r := range rows {
		badge := findBadgeByID(r.BadgeID)
		if badge == nil {
			continue
		}
		fmt.Println()
		if r.UnlockedAt.IsZero() {
			fmt.Printf("  %s  %s\n", "🔒", badge.Name)
			fmt.Printf("      %s\n", badge.Description)
			if r.ProgressMax > 0 {
				p := r.ProgressCurrent
				if p > r.ProgressMax {
					p = r.ProgressMax
				}
				bar := progressBar(p, r.ProgressMax, 20)
				fmt.Printf("      %s %d/%d\n", bar, p, r.ProgressMax)
			}
		} else {
			fmt.Printf("  %s  %s\n", badge.Icon, badge.Name)
			fmt.Printf("      Earned: %s\n", r.UnlockedAt.Format("Jan 2, 2006 15:04"))
		}
	}
	fmt.Println()
}

func findBadgeByID(id quiz.BadgeID) *quiz.Badge {
	for _, b := range quiz.BadgeList {
		if b.ID == id {
			return &b
		}
	}
	return nil
}

func progressBar(current, max, width int) string {
	if max <= 0 {
		return strings.Repeat(" ", width)
	}
	filled := current * width / max
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}
