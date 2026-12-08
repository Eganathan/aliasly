package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aliasly/internal/alias"
)

func TestWriteAgentBlockKeepsTheRest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CLAUDE.md")
	if err := os.WriteFile(path, []byte("# Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := writeAgentBlock(path); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(path)
	if string(data) != "# Mine\n\n"+agentBlock {
		t.Errorf("unexpected content:\n%s", data)
	}

	if err := os.WriteFile(path, []byte(agentBegin+"\nhalf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if writeAgentBlock(path) == nil {
		t.Error("a broken block was overwritten")
	}
}

func TestPickedArgs(t *testing.T) {
	a := alias.Alias{Command: "x {{dir}} {{env}} {{tag}}", Params: []alias.Param{
		{Name: "dir", Default: "$HOME"}, {Name: "env"}, {Name: "tag", Default: "v1"},
	}}
	// dir is left alone, env is typed, tag is left alone
	picked, args := pickedArgs(a, []string{"$HOME", "my env", "v1"})
	got, err := alias.ParseCommand(picked, args)
	if err != nil || got != "x $HOME 'my env' v1" {
		t.Errorf("got %q (%v)", got, err)
	}
	if strings.Contains(a.Command, "'") || a.Params[0].Raw {
		t.Error("the saved alias was changed")
	}
}
