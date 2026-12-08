package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

const (
	agentBegin = "<!-- aliasly:begin -->"
	agentEnd   = "<!-- aliasly:end -->"
)

// agentBlock tells an AI agent how to use aliases safely.
const agentBlock = agentBegin + `
## Commands (Aliasly)

The user keeps their usual commands as aliases.

- Before working out a long command (build, test, run, deploy), check ` + "`al list --brief`" + `.
- Run one with ` + "`al <name> [values]`" + `. The bare ` + "`<name>`" + ` may not exist in your shell.
- ` + "`al show <name> [values]`" + ` prints the command without running it. Check it before anything that
  changes, deletes, publishes or deploys.
- Do not add, edit or remove aliases, or run ` + "`al sync`" + ` or ` + "`al push`" + `, unless asked.
` + agentEnd + "\n"

// agentFile is the file to write the block into; empty prints it.
var agentFile string

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Tell AI agents how to use your aliases",
	Long: `Print instructions for an AI coding agent, or write them into a file.
Writing again replaces only the marked block.

Examples:
  al agent                       # print
  al agent --write CLAUDE.md     # Claude Code
  al agent --write AGENTS.md     # other agents`,
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		if agentFile == "" {
			fmt.Print(agentBlock)
			return
		}
		exitOnError(writeAgentBlock(agentFile))
		fmt.Printf("Wrote the Aliasly block to %s\n", agentFile)
	},
}

// writeAgentBlock adds the block to a file, or replaces the one already there.
func writeAgentBlock(path string) error {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(data)

	start := strings.Index(text, agentBegin)
	switch {
	case start >= 0:
		length := strings.Index(text[start:], agentEnd)
		if length < 0 {
			return errors.New("the file has a begin marker without an end marker; fix it first")
		}
		rest := strings.TrimPrefix(text[start+length+len(agentEnd):], "\n")
		text = text[:start] + agentBlock + rest
	case text == "":
		text = agentBlock
	default:
		text = strings.TrimRight(text, "\n") + "\n\n" + agentBlock
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func init() {
	agentCmd.Flags().StringVar(&agentFile, "write", "", "Write the block into this file")
	rootCmd.AddCommand(agentCmd)
}
