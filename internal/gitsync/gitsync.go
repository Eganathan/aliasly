// Package gitsync keeps profile files in the user's own git repository.
// It uses the installed git, so al never handles passwords or tokens.
// Nothing from the repository is ever executed.
package gitsync

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"unicode"

	"aliasly/internal/config"
)

func repoDir() string    { return filepath.Join(config.GetConfigDir(), "source") }
func syncedFile() string { return filepath.Join(config.GetConfigDir(), "synced") }

// git runs git in the local copy of the source. Hooks are switched off.
func git(args ...string) (string, error) {
	full := append([]string{"-C", repoDir(), "-c", "core.hooksPath=/dev/null"}, args...)
	cmd := exec.Command("git", full...)
	var out, errOut bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, &out, &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(errOut.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// Source returns the repository address, or "" when none is set.
func Source() string {
	if _, err := os.Stat(filepath.Join(repoDir(), ".git")); err != nil {
		return ""
	}
	url, _ := git("remote", "get-url", "origin")
	return url
}

// AddSource clones the repository that holds the user's profiles.
func AddSource(url string) error {
	if current := Source(); current != "" {
		return fmt.Errorf("a source is already set (%s); run 'al source remove' first", current)
	}
	if strings.HasPrefix(url, "-") {
		return errors.New("invalid repository address")
	}
	if err := config.EnsureConfigDir(); err != nil {
		return err
	}
	cmd := exec.Command("git", "clone", "--quiet", "--", url, repoDir())
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// RemoveSource forgets the repository. Local profiles stay.
func RemoveSource() error {
	if err := os.RemoveAll(repoDir()); err != nil {
		return err
	}
	err := os.Remove(syncedFile())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// fetch updates the local copy to match the repository and returns its commit,
// which is "" for a repository with no commits yet.
func fetch() (string, error) {
	if Source() == "" {
		return "", errors.New("no source set; run 'al source add <git-url>' first")
	}
	if _, err := git("fetch", "--quiet", "origin"); err != nil {
		return "", err
	}
	branch, err := git("symbolic-ref", "--short", "HEAD")
	if err != nil {
		return "", err
	}
	head, err := git("rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+branch)
	if err != nil {
		return "", nil
	}
	_, err = git("reset", "--quiet", "--hard", head)
	return head, err
}

// File is a profile waiting to be applied or published.
type File struct {
	Profile string
	Data    []byte
	// Delete means the profile was removed on the other side
	Delete bool
	// Changes describes the difference, one line each, safe to print
	Changes []string
}

// Pending is the result of comparing the repository with this machine.
type Pending struct {
	Files []File
	head  string
}

// lastSynced returns the commit this machine last matched, or "".
func lastSynced() string {
	data, _ := os.ReadFile(syncedFile())
	return string(data)
}

// profilesAt returns the profile files of one commit. A commit that no longer
// exists (or "") gives none, which is treated like a first sync.
func profilesAt(commit string) map[string]string {
	files := map[string]string{}
	if commit == "" {
		return files
	}
	list, err := git("ls-tree", "--name-only", commit)
	if err != nil {
		return files
	}
	for _, file := range strings.Split(list, "\n") {
		name, ok := strings.CutSuffix(file, config.ProfileSuffix)
		if !ok || config.ValidateProfileName(name) != nil {
			continue
		}
		if id, err := git("rev-parse", commit+":"+file); err == nil {
			files[name] = id
		}
	}
	return files
}

// Incoming fetches the repository and lists what changed there since the last
// sync and differs from this machine. It applies nothing.
func Incoming() (*Pending, error) {
	head, err := fetch()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(repoDir())
	if err != nil {
		return nil, err
	}
	base, now := profilesAt(lastSynced()), profilesAt(head)

	pending := &Pending{head: head}
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), config.ProfileSuffix)
		if !ok {
			continue
		}
		// A symlink could point at any file on this machine
		if !entry.Type().IsRegular() {
			return nil, fmt.Errorf("%s is not a regular file", entry.Name())
		}
		if err := config.ValidateProfileName(name); err != nil {
			return nil, err
		}
		// Untouched in the repository: what this machine did to it stands
		if base[name] != "" && base[name] == now[name] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(repoDir(), entry.Name()))
		if err != nil {
			return nil, err
		}
		incoming, err := config.ParseProfile(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		exists := config.ProfileExists(name)
		var current []config.Alias
		if exists {
			if current, err = config.ReadSet(name); err != nil {
				return nil, err
			}
		}
		changes := diff(current, incoming)
		if len(changes) > 0 || !exists {
			pending.Files = append(pending.Files, File{Profile: name, Data: data, Changes: changes})
		}
	}

	// Removed from the repository since the last sync
	for _, name := range sortedKeys(base) {
		if now[name] == "" && config.ProfileExists(name) {
			pending.Files = append(pending.Files, File{
				Profile: name, Delete: true,
				Changes: []string{"- the whole profile (removed from the repository)"},
			})
		}
	}
	return pending, nil
}

// Apply makes the incoming changes and remembers the commit they came from.
func (p *Pending) Apply() error {
	if err := os.MkdirAll(config.ProfilesDir(), 0o755); err != nil {
		return err
	}
	for _, f := range p.Files {
		var err error
		if f.Delete {
			err = os.Remove(config.SetPath(f.Profile))
		} else {
			err = os.WriteFile(config.SetPath(f.Profile), f.Data, 0o644)
		}
		if err != nil {
			return err
		}
	}
	return os.WriteFile(syncedFile(), []byte(p.head), 0o644)
}

// Outgoing lists how this machine's profiles differ from the repository. It
// refuses while the repository has commits this machine has not synced, so
// publishing cannot silently overwrite them.
func Outgoing() ([]File, error) {
	head, err := fetch()
	if err != nil {
		return nil, err
	}
	if head != "" && head != lastSynced() {
		return nil, errors.New("the repository has changes you have not synced; run 'al sync' first")
	}

	names, err := config.ListProfiles()
	if err != nil {
		return nil, err
	}
	files := []File{}
	for _, name := range names {
		data, err := os.ReadFile(config.SetPath(name))
		if err != nil {
			return nil, err
		}
		local, err := config.ParseProfile(data)
		if err != nil {
			return nil, fmt.Errorf("profile %q: %w", name, err)
		}
		var remote []config.Alias
		old, err := os.ReadFile(filepath.Join(repoDir(), name+config.ProfileSuffix))
		if err == nil {
			if bytes.Equal(old, data) {
				continue
			}
			remote, _ = config.ParseProfile(old)
		}
		files = append(files, File{Profile: name, Data: data, Changes: diff(remote, local)})
	}

	// Synced before and gone from this machine: it was removed here
	for _, name := range sortedKeys(profilesAt(head)) {
		if !config.ProfileExists(name) {
			files = append(files, File{
				Profile: name, Delete: true,
				Changes: []string{"- the whole profile (you removed it)"},
			})
		}
	}
	return files, nil
}

// Publish commits the given changes and pushes them.
func Publish(files []File) error {
	for _, f := range files {
		name := f.Profile + config.ProfileSuffix
		if f.Delete {
			if _, err := git("rm", "--quiet", "--", name); err != nil {
				return err
			}
			continue
		}
		if err := os.WriteFile(filepath.Join(repoDir(), name), f.Data, 0o644); err != nil {
			return err
		}
		if _, err := git("add", "--", name); err != nil {
			return err
		}
	}
	if _, err := git("commit", "--quiet", "-m", "Update aliasly profiles"); err != nil {
		return err
	}
	if _, err := git("push", "--quiet", "origin", "HEAD"); err != nil {
		return err
	}
	head, err := git("rev-parse", "HEAD")
	if err != nil {
		return err
	}
	return os.WriteFile(syncedFile(), []byte(head), 0o644)
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// diff describes how to get from one list of aliases to another. Everything
// that can run as shell code is shown: commands, defaults and raw parameters.
func diff(from, to []config.Alias) []string {
	old := make(map[string]config.Alias)
	for _, a := range from {
		old[a.Name] = a
	}

	var lines []string
	for _, a := range to {
		before, existed := old[a.Name]
		delete(old, a.Name)
		switch {
		case !existed:
			lines = append(lines, "+ "+describe(a))
		case !reflect.DeepEqual(before, a):
			lines = append(lines, "~ "+describe(a)+"\n      was: "+describe(before))
		}
	}
	var removed []string
	for name := range old {
		removed = append(removed, "- "+visible(name))
	}
	sort.Strings(removed)
	return append(lines, removed...)
}

func describe(a config.Alias) string {
	text := visible(a.Name) + ": " + visible(a.Command)
	for _, p := range a.Params {
		if p.Default != "" {
			text += fmt.Sprintf(" [%s default: %s]", p.Name, visible(p.Default))
		}
		if p.Raw {
			text += fmt.Sprintf(" [%s is raw shell code]", p.Name)
		}
	}
	return text
}

// visible escapes line breaks and terminal control codes, which could
// otherwise hide part of a command during review.
func visible(s string) string {
	if strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return fmt.Sprintf("%q", s)
	}
	return s
}
