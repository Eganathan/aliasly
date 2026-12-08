package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aliasly/internal/config"
)

// found is an alias read from a shell config file.
type found struct {
	name, command, file string
}

// currentShellOnly are commands that change the shell they run in. An al alias
// runs in a new shell, so it could not do that.
var currentShellOnly = map[string]bool{
	"cd": true, "pushd": true, "popd": true, "export": true, "unset": true,
	"source": true, ".": true, "alias": true, "unalias": true, "set": true,
}

// shellFiles are the places people usually define aliases.
func shellFiles() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var files []string
	for _, name := range []string{
		".zshrc", ".zsh_aliases", ".zprofile", ".bashrc", ".bash_aliases",
		".bash_profile", ".aliases", ".config/fish/config.fish",
	} {
		files = append(files, filepath.Join(home, name))
	}
	return files
}

// parseShellAliases reads "alias name=value" lines (and fish's
// "alias name value"). Lines it cannot read exactly are returned as skipped.
func parseShellAliases(text, file string) (aliases []found, skipped []string) {
	for _, line := range strings.Split(text, "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "alias ")
		if !ok {
			continue
		}
		rest = strings.TrimSpace(rest)
		end := strings.IndexAny(rest, "= \t")
		if end <= 0 {
			skipped = append(skipped, line)
			continue
		}
		name := rest[:end]
		value := rest[end+1:]
		if rest[end] != '=' {
			value = strings.TrimSpace(value)
		}
		command, ok := shellWord(value)
		if !ok || command == "" || config.ValidateName(name) != nil {
			skipped = append(skipped, line)
			continue
		}
		aliases = append(aliases, found{name, command, file})
	}
	return aliases, skipped
}

// shellWord removes one level of shell quoting from a single word. It fails if
// anything but a comment follows, or a quote is left open.
func shellWord(s string) (string, bool) {
	var out strings.Builder
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '\'':
			if c == '\'' {
				quote = 0
			} else {
				out.WriteByte(c)
			}
		case c == '\\' && i+1 < len(s) && (quote == 0 || strings.IndexByte("\"\\$`", s[i+1]) >= 0):
			i++
			out.WriteByte(s[i])
		case quote == '"':
			if c == '"' {
				quote = 0
			} else {
				out.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote = c
		case c == ' ' || c == '\t':
			rest := strings.TrimSpace(s[i:])
			return out.String(), rest == "" || strings.HasPrefix(rest, "#")
		default:
			out.WriteByte(c)
		}
	}
	return out.String(), quote == 0
}

// importable keeps the last definition of each name, writes out aliases that
// build on other aliases, and drops the ones al cannot run.
func importable(aliases []found) (ready []found, notes []string) {
	byName := map[string]found{}
	var order []string
	for _, a := range aliases {
		if _, seen := byName[a.name]; !seen {
			order = append(order, a.name)
		}
		byName[a.name] = a
	}

	for _, name := range order {
		a := byName[name]
		used := map[string]bool{name: true}
		for {
			first, rest, _ := strings.Cut(a.command, " ")
			other, ok := byName[first]
			if !ok || used[first] {
				break
			}
			used[first] = true
			a.command = strings.TrimSpace(other.command + " " + rest)
		}
		first, _, _ := strings.Cut(a.command, " ")
		if currentShellOnly[first] {
			notes = append(notes, fmt.Sprintf("%s: '%s' only works as a shell alias", name, first))
			continue
		}
		ready = append(ready, a)
	}
	return ready, notes
}

// importFromShell shows the aliases found in the files and adds the new ones
// after a yes. The files are only read.
func importFromShell(files []string, set string) {
	if len(files) == 0 {
		files = shellFiles()
	}
	var all []found
	var skipped []string
	for _, file := range files {
		data, err := os.ReadFile(file)
		if os.IsNotExist(err) {
			continue
		}
		exitOnError(err)
		aliases, bad := parseShellAliases(string(data), file)
		all = append(all, aliases...)
		skipped = append(skipped, bad...)
	}

	ready, notes := importable(all)
	var fresh []found
	for _, a := range ready {
		if _, exists := config.FindIn(set, a.name); !exists {
			fresh = append(fresh, a)
		}
	}

	for _, line := range skipped {
		notes = append(notes, "could not read: "+strings.TrimSpace(line))
	}
	if len(notes) > 0 {
		fmt.Println("Left out:")
		for _, note := range notes {
			fmt.Println("  " + printable(note))
		}
		fmt.Println()
	}
	if len(fresh) == 0 {
		fmt.Printf("Found %d shell alias(es), nothing new to import\n", len(ready))
		return
	}

	for _, a := range fresh {
		fmt.Printf("  %s: %s\n", a.name, printable(a.command))
	}
	fmt.Println()
	if !confirm(fmt.Sprintf("Import these %d alias(es)?", len(fresh))) {
		fmt.Println("Nothing imported.")
		return
	}
	for _, a := range fresh {
		exitOnError(config.AddTo(set, config.Alias{
			Name: a.name, Command: a.command,
			Description: "Imported from " + filepath.Base(a.file),
		}))
		if isCommandName(a.name) {
			fmt.Println(shadowNote(a.name))
		}
	}
	fmt.Println("Imported. Your shell files were not changed; delete the old lines when you are happy.")
}
