package alias

import (
	"os/exec"
	"testing"
)

// Each command is run in real shells: the value must come out as the same text.
func TestValuesStayText(t *testing.T) {
	commands := []string{
		`printf %s {{v}}`,
		`printf %s "{{v}}"`,
		`printf %s '{{v}}'`,
		`printf %s "$(printf %s {{v}})"`,
		`printf %s "$(printf %s "{{v}}")"`,
		`(printf %s {{v}})`,
		`printf %s "it's" >/dev/null; printf %s {{v}}`,
	}
	values := []string{
		`hello world`, `$(echo RAN)`, "`echo RAN`", `"; echo RAN; "`, `'; echo RAN; '`,
		`a\b`, `$HOME`, `*`, `a|b&c>d`, `it's "quoted"`,
	}
	for _, shell := range []string{"sh", "bash", "zsh"} {
		if _, err := exec.LookPath(shell); err != nil {
			continue
		}
		for _, command := range commands {
			for _, v := range values {
				a := Alias{Command: command, Params: []Param{{Name: "v", Required: true}}}
				parsed, err := ParseCommand(a, []string{v})
				if err != nil {
					t.Fatal(err)
				}
				out, err := exec.Command(shell, "-c", parsed).Output()
				if err != nil || string(out) != v {
					t.Errorf("%s: %s with %q gave %q (%v)", shell, command, v, out, err)
				}
			}
		}
	}
}

// The same promise in fish, which quotes differently.
func TestValuesStayTextInFish(t *testing.T) {
	if _, err := exec.LookPath("fish"); err != nil {
		t.Skip("fish is not installed")
	}
	commands := []string{`printf %s {{v}}`, `printf %s "{{v}}"`, `printf %s '{{v}}'`}
	values := []string{
		`hello world`, `$(echo RAN)`, `(echo RAN)`, `"; echo RAN; "`, `'; echo RAN; '`,
		`a\b`, `a\'b`, `$HOME`, `*`, `a|b&c>d`,
	}
	for _, command := range commands {
		for _, v := range values {
			a := Alias{Command: command, Params: []Param{{Name: "v", Required: true}}}
			parsed, err := parseCommand(a, []string{v}, true)
			if err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("fish", "--no-config", "-c", parsed).Output()
			if err != nil || string(out) != v {
				t.Errorf("fish: %s with %q gave %q (%v)", command, v, out, err)
			}
		}
	}
}

func TestParseCommand(t *testing.T) {
	cases := []struct {
		name  string
		alias Alias
		args  []string
		want  string
	}{
		{"extra args", Alias{Command: "git status\n"}, []string{"-s", "a b"}, `git status -s 'a b'`},
		{"default is shell code", Alias{Command: "ls {{d}}", Params: []Param{{Name: "d", Default: "~/x"}}}, nil, "ls ~/x"},
		{"raw", Alias{Command: "ls {{f}}", Params: []Param{{Name: "f", Raw: true}}}, []string{"-a -l"}, "ls -a -l"},
	}
	for _, c := range cases {
		got, err := ParseCommand(c.alias, c.args)
		if err != nil || got != c.want {
			t.Errorf("%s: got %q (%v), want %q", c.name, got, err, c.want)
		}
	}
}
