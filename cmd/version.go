package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// versionCmd prints the installed version, same as "al --version".
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show the installed version",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("al version %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
