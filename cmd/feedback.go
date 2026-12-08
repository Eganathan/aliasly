package cmd

import (
	"fmt"
	"net/url"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

const newIssueURL = "https://github.com/Eganathan/aliasly/issues/new"

// ideaFeedback marks the issue as a suggestion instead of a bug.
var ideaFeedback bool

var feedbackCmd = &cobra.Command{
	Use:   "feedback [title]",
	Short: "Report a bug or suggest an idea on GitHub",
	Long: `Open a pre-filled GitHub issue in your browser.

Nothing is sent until you submit it there. Only the al version and your
operating system are filled in; your aliases are never included.

Examples:
  al feedback "al list shows nothing"
  al feedback --idea "support profiles"`,
	Run: runFeedbackCmd,
}

func init() {
	feedbackCmd.Flags().BoolVar(&ideaFeedback, "idea", false, "Suggest an idea instead of reporting a bug")
	rootCmd.AddCommand(feedbackCmd)
}

func runFeedbackCmd(cmd *cobra.Command, args []string) {
	link := feedbackURL(strings.Join(args, " "), ideaFeedback)

	// The link is always printed, for machines without a browser
	fmt.Println("Open this link to file your feedback:")
	fmt.Println(link)

	// Failing to open a browser is fine, the link is already shown
	_ = openBrowser(link)
}

// feedbackURL builds the link to a pre-filled GitHub issue.
func feedbackURL(title string, idea bool) string {
	label, body := "bug", "**What happened?**\n\n\n**What did you expect?**\n\n\n**Steps to reproduce**\n\n"
	if idea {
		label, body = "enhancement", "**What would you like al to do?**\n\n\n**Why would it help?**\n\n"
	}
	body += fmt.Sprintf("\n---\nal %s on %s/%s", Version, runtime.GOOS, runtime.GOARCH)

	query := url.Values{"labels": {label}, "body": {body}}
	if title != "" {
		query.Set("title", title)
	}
	return newIssueURL + "?" + query.Encode()
}
