package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/quiz"
)

func init() {
	playlistCreateCmd.Flags().StringP("profile", "p", "default", "Profile name")
	playlistCreateCmd.Flags().StringP("domains", "d", "", "Comma-separated domains")
	playlistCreateCmd.Flags().IntP("count", "n", 20, "Number of questions (1-200)")
	playlistCreateCmd.Flags().String("difficulty", "", "Difficulty filter (easy, medium, hard)")
	playlistCreateCmd.Flags().StringP("version", "v", "v1.1", "Blueprint version")

	playlistLsCmd.Flags().StringP("profile", "p", "default", "Profile name")
	playlistShowCmd.Flags().StringP("profile", "p", "default", "Profile name")
	playlistRmCmd.Flags().StringP("profile", "p", "default", "Profile name")

	playlistCmd.AddCommand(playlistCreateCmd)
	playlistCmd.AddCommand(playlistLsCmd)
	playlistCmd.AddCommand(playlistShowCmd)
	playlistCmd.AddCommand(playlistRmCmd)
	rootCmd.AddCommand(playlistCmd)
}

var playlistCmd = &cobra.Command{
	Use:   "playlist",
	Short: "Manage saved question playlists",
	Long: `Create, list, and manage reusable question playlists.
Use 'crucible quiz --playlist <name>' to load a saved set.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var playlistCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new question playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		profile, _ := cmd.Flags().GetString("profile")
		domainsStr, _ := cmd.Flags().GetString("domains")
		count, _ := cmd.Flags().GetInt("count")
		difficulty, _ := cmd.Flags().GetString("difficulty")
		version, _ := cmd.Flags().GetString("version")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)
		var domains []string
		if domainsStr != "" {
			domains = strings.Split(domainsStr, ",")
		}

		if err := engine.CreatePlaylist(name, profile, domains, count, difficulty, version); err != nil {
			return err
		}
		fmt.Printf("Playlist %q created.\n", name)
		return nil
	},
}

var playlistLsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List saved playlists",
	RunE: func(cmd *cobra.Command, args []string) error {
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)
		lists, err := engine.ListPlaylists(profile)
		if err != nil {
			return err
		}

		if len(lists) == 0 {
			fmt.Println("No playlists saved.")
			return nil
		}

		fmt.Println()
		for _, l := range lists {
			domains := "all"
			if len(l.Domains) > 0 {
				domains = strings.Join(l.Domains, ", ")
			}
			diff := l.Difficulty
			if diff == "" {
				diff = "any"
			}
			fmt.Printf("  %s\n", l.Name)
			fmt.Printf("    %d questions · %s · %s · %s\n", l.Count, l.BlueprintVer, diff, domains)
		}
		fmt.Println()
		return nil
	},
}

var playlistShowCmd = &cobra.Command{
	Use:   "show <name>",
	Short: "Show playlist details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)
		l, err := engine.GetPlaylist(profile, name)
		if err != nil {
			return err
		}

		domains := "all"
		if len(l.Domains) > 0 {
			domains = strings.Join(l.Domains, ", ")
		}
		diff := l.Difficulty
		if diff == "" {
			diff = "any"
		}

		fmt.Println()
		fmt.Printf("  Name:       %s\n", l.Name)
		fmt.Printf("  Questions:  %d\n", l.Count)
		fmt.Printf("  Version:    %s\n", l.BlueprintVer)
		fmt.Printf("  Difficulty: %s\n", diff)
		fmt.Printf("  Domains:    %s\n", domains)
		fmt.Printf("  Created:    %s\n", l.CreatedAt)
		fmt.Println()
		return nil
	},
}

var playlistRmCmd = &cobra.Command{
	Use:   "rm <name>",
	Short: "Delete a playlist",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		profile, _ := cmd.Flags().GetString("profile")

		if err := db.Init(""); err != nil {
			return fmt.Errorf("database init: %w", err)
		}
		defer db.Close()

		engine := quiz.NewEngine(db.DB)
		if err := engine.DeletePlaylist(profile, name); err != nil {
			return err
		}
		fmt.Printf("Playlist %q deleted.\n", name)
		return nil
	},
}
