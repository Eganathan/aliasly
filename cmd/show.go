package cmd

import (
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"aliasly/internal/alias"
)

var showCmd = &cobra.Command{
	Use:   "show <alias> [params...]",
	Short: "Print the command an alias would run, without running it",
	Long: `Print the exact command an alias would run. Nothing is executed.

Examples:
  al show gp               # the command with its default
  al show gp feature-x     # the command for these values`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		a, found := alias.Find(args[0])
		if !found {
			exitOnError(fmt.Errorf("alias '%s' not found", args[0]))
		}
		command, err := alias.Preview(a, args[1:])
		if err != nil {
			// Missing values: show the template and what it needs
			fmt.Println(printable(a.Command))
			fmt.Fprintf(os.Stderr, "%v\nUsage: al %s\n", err, alias.BuildUsageString(a))
			os.Exit(1)
		}
		fmt.Println(printable(command))
	},
}

// printable escapes terminal control codes, which could hide part of a command.
// Line breaks and tabs are kept.
func printable(s string) string {
	hidden := func(r rune) bool { return r != '\n' && r != '\t' && !unicode.IsPrint(r) }
	if strings.IndexFunc(s, hidden) >= 0 {
		return fmt.Sprintf("%q", s)
	}
	return s
}

func init() {
	// Everything after the alias name belongs to the alias, flags included
	showCmd.Flags().SetInterspersed(false)
	rootCmd.AddCommand(showCmd)
}
