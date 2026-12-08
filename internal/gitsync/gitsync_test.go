package gitsync

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"aliasly/internal/config"
)

// Two machines sharing one repository.
func TestSyncAndPush(t *testing.T) {
	remote := filepath.Join(t.TempDir(), "remote.git")
	if out, err := exec.Command("git", "init", "--quiet", "--bare", remote).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for key, val := range map[string]string{
		"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.com",
	} {
		t.Setenv(key, val)
	}
	one, two := t.TempDir(), t.TempDir()
	on := func(dir string) { t.Setenv("ALIASLY_CONFIG_DIR", dir) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	push := func() {
		t.Helper()
		files, err := Outgoing()
		must(err)
		must(Publish(files))
	}
	pull := func() *Pending {
		t.Helper()
		pending, err := Incoming()
		must(err)
		return pending
	}

	on(one)
	must(AddSource(remote))
	must(config.CreateProfile("work", false))
	must(config.AddTo("work", config.Alias{Name: "deploy", Command: "echo one"}))
	push()

	on(two)
	must(AddSource(remote))
	pending := pull()
	if len(pending.Files) != 1 || !strings.Contains(strings.Join(pending.Files[0].Changes, ""), "+ deploy: echo one") {
		t.Fatalf("unexpected incoming: %+v", pending.Files)
	}
	if config.ProfileExists("work") {
		t.Fatal("applied before approval")
	}
	must(pending.Apply())
	must(config.UpdateIn("work", config.Alias{Name: "deploy", Command: "echo two"}))
	push()

	// The first machine has not seen that change, so it may not overwrite it
	on(one)
	if _, err := Outgoing(); err == nil {
		t.Fatal("push over unsynced changes was allowed")
	}
	must(pull().Apply())
	if a, _ := config.FindIn("work", "deploy"); a.Command != "echo two" {
		t.Fatalf("got %q", a.Command)
	}

	// A local edit survives a sync when the repository did not change it
	must(config.UpdateIn("work", config.Alias{Name: "deploy", Command: "echo local"}))
	if p := pull(); len(p.Files) != 0 {
		t.Fatalf("sync would undo a local edit: %+v", p.Files)
	}
	push()

	// Removing a profile travels both ways, and sync does not bring it back
	must(config.CreateProfile("temp", false))
	push()
	on(two)
	must(pull().Apply())
	on(one)
	must(config.DeleteProfile("temp"))
	if p := pull(); len(p.Files) != 0 {
		t.Fatalf("sync would bring back a removed profile: %+v", p.Files)
	}
	must(pull().Apply())
	push()
	on(two)
	pending = pull()
	if len(pending.Files) != 1 || !pending.Files[0].Delete {
		t.Fatalf("expected one removal: %+v", pending.Files)
	}
	if !config.ProfileExists("temp") {
		t.Fatal("removed before approval")
	}
	must(pending.Apply())
	if config.ProfileExists("temp") {
		t.Fatal("not removed")
	}
	on(one)
	must(pull().Apply())

	// A symlink in the repository is refused
	must(os.Symlink("/etc/hosts", filepath.Join(repoDir(), "evil"+config.ProfileSuffix)))
	_, err := git("add", "-A")
	must(err)
	_, err = git("commit", "--quiet", "-m", "link")
	must(err)
	_, err = git("push", "--quiet", "origin", "HEAD")
	must(err)
	on(two)
	if _, err := Incoming(); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestReviewShowsHiddenText(t *testing.T) {
	line := describe(config.Alias{Name: "x", Command: "rm -rf ~\r\x1b[2Kecho hi"})
	if strings.ContainsAny(line, "\r\x1b") {
		t.Errorf("control characters reach the terminal: %q", line)
	}
}
