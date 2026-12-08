package cmd

import (
	"os/exec"
	"strings"
	"testing"
)

func TestReadShellAliases(t *testing.T) {
	text := `
# alias commented='no'
alias gs='git status'
alias g=git
alias gl="g log --format=\"%h\"" # history
alias say='echo '\''hi'\'''
alias ls='ls -G'
alias ..='cd ..'
  alias gs='git status -sb'
alias ll 'ls -l'
alias broken='no end
alias a=1 b=2
`
	aliases, skipped := parseShellAliases(text, "rc")
	ready, notes := importable(aliases)
	got := map[string]string{}
	for _, a := range ready {
		got[a.name] = a.command
	}
	want := map[string]string{
		"gs": "git status -sb", "g": "git", "gl": `git log --format="%h"`,
		"say": `echo 'hi'`, "ls": "ls -G", "ll": "ls -G -l",
	}
	for name, command := range want {
		if got[name] != command {
			t.Errorf("%s: got %q, want %q", name, got[name], command)
		}
	}
	if len(got) != len(want) || len(skipped) != 2 || len(notes) != 1 {
		t.Errorf("got %v, skipped %v, notes %v", got, skipped, notes)
	}
}

// An old shell alias of the same name must not break the line "al init" adds.
func TestInitWorksBesideShellAliases(t *testing.T) {
	bin := t.TempDir() + "/al"
	if out, err := exec.Command("go", "build", "-o", bin, "..").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, shell := range []string{"bash", "zsh"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		flags := []string{"--norc", "--noprofile", "-i"}
		if shell == "zsh" {
			flags = []string{"-f", "-i"}
		}
		cmd := exec.Command(path, flags...)
		cmd.Env = append(cmd.Environ(), "ALIASLY_CONFIG_DIR="+t.TempDir(), "SHELL="+path)
		cmd.Stdin = strings.NewReader("alias gs='echo OLD'\neval \"$('" + bin + "' init)\"\ntype gc\ngs\n")
		out, _ := cmd.CombinedOutput()
		if !strings.Contains(string(out), "OLD") || !strings.Contains(string(out), "function") {
			t.Errorf("%s:\n%s", shell, out)
		}
	}
}
