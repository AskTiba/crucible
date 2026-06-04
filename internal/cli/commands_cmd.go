package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var skipCmds = map[string]bool{"help": true, "commands": true, "completion": true}

func commandCategory(name string) string {
	switch name {
	case "quiz", "exam", "review":
		return "Practice"
	case "progress":
		return "Stats"
	case "seed", "backfill-refids", "backfill-difficulty":
		return "Data"
	default:
		return "System"
	}
}

func init() {
	rootCmd.AddCommand(commandsCmd)
}

var commandsCmd = &cobra.Command{
	Use:   "commands",
	Short: "List all available commands with their flags",
	Long:  "List all available crucible commands with their descriptions and flags.",
	RunE: func(cmd *cobra.Command, args []string) error {
		printCommands(cmd)
		return nil
	},
}

func printCommands(_ *cobra.Command) {
	groups := []string{"Practice", "Stats", "Data", "System"}
	cmdsByGroup := make(map[string][]*cobra.Command)

	for _, sub := range rootCmd.Commands() {
		if skipCmds[sub.Name()] || sub.Hidden {
			continue
		}
		cat := commandCategory(sub.Name())
		cmdsByGroup[cat] = append(cmdsByGroup[cat], sub)
	}

	first := true
	for _, group := range groups {
		cmds, ok := cmdsByGroup[group]
		if !ok || len(cmds) == 0 {
			continue
		}
		if !first {
			fmt.Println()
		}
		first = false

		sep := strings.Repeat("─", 50)
		fmt.Printf("  %s\n", group)
		fmt.Printf("  %s\n\n", sep)

		for _, sub := range cmds {
			fmt.Printf("  crucible %s\n", sub.Name())
			if sub.Long != "" {
				fmt.Printf("    %s\n", sub.Long)
			} else {
				fmt.Printf("    %s\n", sub.Short)
			}

			flags := make([]*pflag.Flag, 0)
			sub.LocalFlags().VisitAll(func(f *pflag.Flag) {
				flags = append(flags, f)
			})
			if len(flags) > 0 {
				fmt.Println()
				sort.Slice(flags, func(i, j int) bool {
					return flags[i].Name < flags[j].Name
				})
				for _, f := range flags {
					shorthand := ""
					if f.Shorthand != "" {
						shorthand = fmt.Sprintf("-%s, ", f.Shorthand)
					}
					def := f.DefValue
					if def == "" {
						def = ""
					} else {
						def = fmt.Sprintf(" (default %s)", def)
					}
					fmt.Printf("      %s--%s  %s%s\n", shorthand, f.Name, f.Usage, def)
				}
			}
			fmt.Println()
		}
	}
}
