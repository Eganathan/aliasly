package cmd

import (
	"fmt"
	"os"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"

	"aliasly/internal/config"
)

// copyDefault starts a new profile with the default aliases.
var copyDefault bool

var useCmd = &cobra.Command{
	Use:   "use <profile>",
	Short: "Switch the active profile",
	Long: `Switch the active profile. Your default aliases stay loaded, and the
profile's aliases win when both have the same name.

Examples:
  al use work       # Load the work profile
  al use default    # Back to only the default aliases`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		exitOnError(config.UseProfile(args[0]))
		fmt.Printf("Using %s\n", args[0])
	},
}

var profileCmd = &cobra.Command{
	Use:     "profile",
	Aliases: []string{"profiles"},
	Short:   "List, create and remove profiles",
	Args:    cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		names, err := config.ListProfiles()
		exitOnError(err)
		active := config.ActiveProfile()
		for _, name := range append([]string{""}, names...) {
			mark, label := " ", name
			if name == active {
				mark = "*"
			}
			if name == "" {
				label = "default"
			}
			fmt.Printf("%s %s\n", mark, label)
		}
	},
}

var profileNewCmd = &cobra.Command{
	Use:   "new <name>",
	Short: "Create a profile",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		exitOnError(config.CreateProfile(args[0], copyDefault))
		fmt.Printf("Created profile %s\n", args[0])
		fmt.Printf("Add aliases with 'al add -p %s', switch with 'al use %s'\n", args[0], args[0])
	},
}

var profileRemoveCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Remove a profile and its aliases",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if !config.ProfileExists(args[0]) {
			exitOnError(fmt.Errorf("profile %q not found", args[0]))
		}
		if !confirm(fmt.Sprintf("Remove profile '%s' and its aliases?", args[0])) {
			fmt.Println("Cancelled.")
			return
		}
		exitOnError(config.DeleteProfile(args[0]))
		fmt.Printf("Removed profile %s\n", args[0])
	},
}

// confirm asks a yes/no question; anything but "yes" is no.
func confirm(question string) bool {
	prompt := promptui.Select{Label: question, Items: []string{"No", "Yes"}}
	index, _, err := prompt.Run()
	return err == nil && index == 1
}

func exitOnError(err error) {
	if err != nil {
		printError(err.Error())
		os.Exit(1)
	}
}

func init() {
	profileNewCmd.Flags().BoolVar(&copyDefault, "copy", false, "Start with your default aliases")
	profileCmd.AddCommand(profileNewCmd, profileRemoveCmd)
	rootCmd.AddCommand(useCmd, profileCmd)
}
