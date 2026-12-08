package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/mattn/go-isatty"

	"aliasly/internal/alias"
	"aliasly/internal/config"
)

// interactive reports whether a person is at a terminal. Scripts and agents
// get the help text instead of a menu they cannot answer.
func interactive() bool {
	return isatty.IsTerminal(os.Stdin.Fd()) && isatty.IsTerminal(os.Stdout.Fd())
}

// pick shows a searchable list of aliases, asks for any values and runs the
// chosen one. It returns false when there is nothing to pick.
func pick() bool {
	aliases, err := config.Effective()
	if err != nil || len(aliases) == 0 {
		return false
	}

	items := make([]string, len(aliases))
	for i, a := range aliases {
		text := a.Name + "  " + a.Command
		if a.Description != "" {
			text = a.Name + "  " + a.Description
		}
		items[i] = oneLine(text)
	}

	list := promptui.Select{
		Label: "Type to search, Enter to run (al --help for commands)",
		Items: items,
		Size:  10,
		Searcher: func(input string, i int) bool {
			a := aliases[i]
			all := strings.ToLower(a.Name + " " + a.Description + " " + a.Command)
			return strings.Contains(all, strings.ToLower(input))
		},
		StartInSearchMode: true,
	}
	index, _, err := list.Run()
	if err != nil {
		return true // cancelled
	}
	chosen := aliases[index]

	answers := make([]string, len(chosen.Params))
	for i, p := range chosen.Params {
		prompt := promptui.Prompt{Label: p.Name, Default: p.Default, AllowEdit: true}
		if p.Required {
			prompt.Validate = func(input string) error {
				if input == "" {
					return errors.New("required")
				}
				return nil
			}
		}
		if answers[i], err = prompt.Run(); err != nil {
			return true
		}
	}

	a, args := pickedArgs(chosen, answers)
	command, err := alias.Preview(a, args)
	exitOnError(err)
	fmt.Println("$ " + printable(command))

	code, err := alias.Run(a, args)
	exitOnError(err)
	os.Exit(code)
	return true
}

// pickedArgs turns the answers into arguments. A default left as it was must
// behave as a default (shell code such as $HOME), not as typed text.
func pickedArgs(a alias.Alias, answers []string) (alias.Alias, []string) {
	last := 0
	for i, p := range a.Params {
		if p.Required || answers[i] != p.Default {
			last = i + 1
		}
	}
	params := append([]alias.Param(nil), a.Params...)
	for i := 0; i < last; i++ {
		if !params[i].Required && answers[i] == params[i].Default {
			params[i].Raw = true
		}
	}
	a.Params = params
	return a, answers[:last]
}
