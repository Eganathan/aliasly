package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"aliasly/internal/gitsync"
)

var sourceCmd = &cobra.Command{
	Use:   "source",
	Short: "Show or set the git repository for your profiles",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		if url := gitsync.Source(); url != "" {
			fmt.Println(url)
			return
		}
		fmt.Println("No source set. Run 'al source add <git-url>'")
	},
}

var sourceAddCmd = &cobra.Command{
	Use:   "add <git-url>",
	Short: "Set the git repository for your profiles",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		exitOnError(gitsync.AddSource(args[0]))
		fmt.Println("Source added. Run 'al sync' to get its profiles, 'al push' to publish yours")
	},
}

var sourceRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Forget the repository (local profiles stay)",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		exitOnError(gitsync.RemoveSource())
		fmt.Println("Source removed")
	},
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Get profiles from your repository, after you review them",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		pending, err := gitsync.Incoming()
		exitOnError(err)
		if checkSync {
			if len(pending.Files) == 0 {
				fmt.Println("Already up to date")
				return
			}
			printChanges(pending.Files)
			fmt.Println("Run 'al sync' to apply")
			return
		}
		if len(pending.Files) > 0 {
			printChanges(pending.Files)
			fmt.Println("These commands will run on your machine when you use them.")
			if !confirm("Apply these changes?") {
				fmt.Println("Nothing changed.")
				return
			}
		}
		exitOnError(pending.Apply())
		if len(pending.Files) == 0 {
			fmt.Println("Already up to date")
			return
		}
		fmt.Println("Synced. Run 'al use <profile>' to switch")
	},
}

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Publish your profiles to your repository",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		files, err := gitsync.Outgoing()
		exitOnError(err)
		if len(files) == 0 {
			fmt.Println("Nothing to push")
			return
		}
		printChanges(files)
		fmt.Println("Check there are no passwords or tokens in these commands.")
		if !confirm("Push to " + gitsync.Source() + "?") {
			fmt.Println("Nothing pushed.")
			return
		}
		exitOnError(gitsync.Publish(files))
		fmt.Println("Pushed")
	},
}

// checkSync only reports what sync would do.
var checkSync bool

func printChanges(files []gitsync.File) {
	for _, f := range files {
		fmt.Printf("\nProfile %s\n", f.Profile)
		for _, line := range f.Changes {
			fmt.Println("  " + line)
		}
	}
	fmt.Println()
}

func init() {
	syncCmd.Flags().BoolVar(&checkSync, "check", false, "Only show what would change")
	sourceCmd.AddCommand(sourceAddCmd, sourceRemoveCmd)
	rootCmd.AddCommand(sourceCmd, syncCmd, pushCmd)
}
