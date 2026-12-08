package cmd

import (
	"slices"

	"github.com/spf13/cobra"
)

// runName is the hidden command the shell functions call. Going through it,
// an alias called "sync" or "ls" still runs, instead of al's own command.
const runName = "__run"

var runCmd = &cobra.Command{
	Use:                runName + " <alias> [params...]",
	Hidden:             true,
	DisableFlagParsing: true,
	Args:               cobra.MinimumNArgs(1),
	Run:                runAlias,
}

// isCommandName reports whether "al <name>" means one of al's own commands.
func isCommandName(name string) bool {
	if name == "help" || name == "completion" {
		return true
	}
	for _, c := range rootCmd.Commands() {
		if c.Name() == name || slices.Contains(c.Aliases, name) {
			return true
		}
	}
	return false
}

// shadowNote explains how to run an alias whose name is also a command.
func shadowNote(name string) string {
	return "Note: 'al " + name + "' is an Aliasly command. Run your alias by typing '" + name + "' on its own."
}

func init() {
	rootCmd.AddCommand(runCmd)
}
