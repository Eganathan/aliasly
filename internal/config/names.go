package config

import (
	"fmt"
	"regexp"
)

// safeName matches names that can be written into shell code as they are.
var safeName = regexp.MustCompile(`^[A-Za-z0-9_.][A-Za-z0-9_.:-]*$`)

// shellKeywords cannot be used as function names.
var shellKeywords = map[string]bool{
	"if": true, "then": true, "else": true, "elif": true, "fi": true, "for": true,
	"while": true, "until": true, "do": true, "done": true, "case": true, "esac": true,
	"in": true, "function": true, "select": true, "time": true, "end": true,
}

// ValidateName rejects alias names that would break, or inject code into,
// the shell functions printed by "al init".
func ValidateName(name string) error {
	if !safeName.MatchString(name) || shellKeywords[name] {
		return fmt.Errorf("invalid alias name %q: use letters, numbers, '-' and '_'", name)
	}
	return nil
}
