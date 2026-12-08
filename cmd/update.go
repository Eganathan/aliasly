package cmd

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const (
	latestReleaseURL = "https://github.com/Eganathan/aliasly/releases/latest"
	installScriptURL = "https://raw.githubusercontent.com/Eganathan/aliasly/refs/heads/master/scripts/install.sh"
)

// checkOnly reports whether an update exists without installing it.
var checkOnly bool

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update al to the latest release",
	Long: `Check GitHub for a newer release and install it with the install script.

Examples:
  al update           # Install the latest release if it is newer
  al update --check   # Only report whether a newer release exists`,
	Args: cobra.NoArgs,
	Run:  runUpdateCmd,
}

func init() {
	updateCmd.Flags().BoolVar(&checkOnly, "check", false, "Only check, do not install")
	rootCmd.AddCommand(updateCmd)
}

func runUpdateCmd(cmd *cobra.Command, args []string) {
	latest, err := latestVersion(latestReleaseURL)
	if err != nil {
		printError(fmt.Sprintf("Could not check for updates: %v", err))
		os.Exit(1)
	}

	if !isNewer(latest, Version) {
		fmt.Printf("al %s is up to date\n", Version)
		return
	}

	fmt.Printf("Update available: %s -> %s\n", Version, latest)
	if checkOnly {
		fmt.Println("Run 'al update' to install it")
		return
	}

	// pipefail makes a failed download fail the update
	install := exec.Command("bash", "-c", "set -o pipefail; curl -fsSL "+installScriptURL+" | bash")
	install.Stdin, install.Stdout, install.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := install.Run(); err != nil {
		printError(fmt.Sprintf("Update failed: %v", err))
		os.Exit(1)
	}
}

// latestVersion returns the newest release version, without the leading "v".
// It reads where the "latest release" page redirects to, which avoids the
// rate limit of the GitHub API.
func latestVersion(url string) (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Head(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	_, tag, found := strings.Cut(resp.Header.Get("Location"), "/releases/tag/")
	if !found {
		return "", fmt.Errorf("no release found (GitHub returned %s)", resp.Status)
	}
	return strings.TrimPrefix(tag, "v"), nil
}

// isNewer reports whether version a is higher than b, comparing x.y.z numbers.
func isNewer(a, b string) bool {
	as := strings.Split(strings.TrimPrefix(a, "v"), ".")
	bs := strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(bs[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}
