package alias

import (
	"fmt"
	"regexp"
	"strings"
)

// paramPattern is a regular expression that matches {{paramName}} placeholders.
// The \w+ matches one or more word characters (letters, digits, underscore).
// For example, it will match: {{message}}, {{branch}}, {{version_number}}
var paramPattern = regexp.MustCompile(`\{\{(\w+)\}\}`)

// ParseError represents an error that occurred during command parsing.
// It provides detailed information about what went wrong.
type ParseError struct {
	// Message is the human-readable error message
	Message string

	// ParamName is the name of the parameter that caused the error (if applicable)
	ParamName string
}

// Error implements the error interface for ParseError.
// This allows ParseError to be used wherever a regular error is expected.
func (e *ParseError) Error() string {
	return e.Message
}

// ParseCommand takes an alias and a list of arguments, and returns
// the fully expanded command string with all parameters substituted.
//
// For example:
//   Alias command: git commit -am "{{message}}"
//   Args: ["fix bug"]
//   Result: git commit -am "fix bug"
//
// Argument values are quoted so the shell reads them as text. Arguments beyond
// the defined parameters are added to the end, like a shell alias does.
//
// Returns an error if required parameters are missing.
func ParseCommand(a Alias, args []string) (string, error) {
	return parseCommand(a, args, false)
}

// parseCommand is ParseCommand for a POSIX shell or for fish.
func parseCommand(a Alias, args []string, fish bool) (string, error) {
	values := make(map[string]value)
	for i, param := range a.Params {
		switch {
		case i < len(args):
			values[param.Name] = value{text: args[i], asIs: param.Raw}
		case param.Required:
			return "", &ParseError{
				Message:   fmt.Sprintf("missing required parameter: %s", param.Name),
				ParamName: param.Name,
			}
		default:
			// The alias author wrote the default, so it may use $VARS or ~
			values[param.Name] = value{text: param.Default, asIs: true}
		}
	}

	command, err := substitute(a.Command, values, fish)
	if err != nil {
		return "", err
	}

	if len(args) > len(a.Params) {
		command = strings.TrimRight(command, " \t\r\n")
		for _, arg := range args[len(a.Params):] {
			if !plainValue.MatchString(arg) {
				arg = escape(arg, 0, fish)
			}
			command += " " + arg
		}
	}

	return command, nil
}

// ExtractPlaceholders finds all {{paramName}} placeholders in a command string.
// Returns a list of parameter names (without the curly braces).
// This is useful for validating that all placeholders have corresponding params.
func ExtractPlaceholders(command string) []string {
	// FindAllStringSubmatch returns all matches, including capture groups.
	// For "{{foo}} and {{bar}}", it returns:
	// [["{{foo}}", "foo"], ["{{bar}}", "bar"]]
	matches := paramPattern.FindAllStringSubmatch(command, -1)

	// Extract just the parameter names (the captured group)
	names := make([]string, 0, len(matches))
	for _, match := range matches {
		// match[0] is the full match ({{name}}), match[1] is the capture group (name)
		if len(match) >= 2 {
			names = append(names, match[1])
		}
	}

	return names
}

// ValidatePlaceholders checks that all placeholders in a command
// have corresponding parameter definitions.
// Returns a list of undefined placeholders.
func ValidatePlaceholders(a Alias) []string {
	placeholders := ExtractPlaceholders(a.Command)

	// Build a set of defined parameter names for fast lookup
	defined := make(map[string]bool)
	for _, param := range a.Params {
		defined[param.Name] = true
	}

	// Find placeholders that don't have definitions
	undefined := make([]string, 0)
	for _, placeholder := range placeholders {
		if !defined[placeholder] {
			undefined = append(undefined, placeholder)
		}
	}

	return undefined
}

// FormatExample shows what a command would look like with example values.
// This is useful for displaying help text to users.
//
// For example:
//   Command: git commit -am "{{message}}"
//   Params: [message]
//   Result: git commit -am "your message here"
func FormatExample(a Alias) string {
	command := a.Command

	for _, param := range a.Params {
		placeholder := fmt.Sprintf("{{%s}}", param.Name)

		// Use a descriptive example value
		var exampleValue string
		if param.Default != "" {
			exampleValue = param.Default
		} else {
			exampleValue = "<" + param.Name + ">"
		}

		command = strings.ReplaceAll(command, placeholder, exampleValue)
	}

	return command
}
