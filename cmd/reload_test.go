package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// An open interactive shell must pick up added and removed aliases.
func TestShellPicksUpChanges(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "al")
	if out, err := exec.Command("go", "build", "-o", bin, "..").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	for _, shell := range []string{"bash", "zsh"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		dir := t.TempDir()
		config := filepath.Join(dir, "config.yaml")
		write := func(name, alias string) {
			body := "version: 1\naliases:\n  - name: " + alias + "\n    command: echo ran-" + alias + "\n"
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("config.yaml", "first")
		write("next.yaml", "second")

		cmd := exec.Command(path, "-i")
		if shell == "bash" {
			cmd = exec.Command(path, "--norc", "--noprofile", "-i")
		} else {
			cmd = exec.Command(path, "-f", "-i")
		}
		cmd.Env = append(os.Environ(), "ALIASLY_CONFIG_DIR="+dir, "SHELL="+path)
		cmd.Stdin = strings.NewReader("eval \"$('" + bin + "' init)\"\n" +
			"first\n" +
			"cp '" + filepath.Join(dir, "next.yaml") + "' '" + config + "'\n" +
			"second\n" +
			"first || echo first-is-gone\n")
		out, _ := cmd.CombinedOutput()

		for _, want := range []string{"ran-first", "ran-second", "first-is-gone"} {
			if !strings.Contains(string(out), want) {
				t.Errorf("%s: missing %q in output:\n%s", shell, want, out)
			}
		}
	}
}
