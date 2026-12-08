package alias

import (
	"fmt"
	"regexp"
	"strings"
)

// plainValue matches values that mean the same to a shell with or without quotes.
var plainValue = regexp.MustCompile(`^[A-Za-z0-9_./:@%+=,-]+$`)

// placeholderStart matches a {{name}} placeholder at the start of a string.
var placeholderStart = regexp.MustCompile(`^\{\{(\w+)\}\}`)

// value is what replaces one placeholder.
type value struct {
	text string
	// asIs is true for text the alias author wrote (defaults) or asked to be
	// treated as shell code (raw parameters).
	asIs bool
}

// shellContext is the quoting state at one level of command substitution.
type shellContext struct {
	quote  byte // 0, '\'' or '"'
	closer byte // ')' or '`' inside a command substitution
	depth  int  // unmatched "(" inside it
}

// substitute replaces placeholders in a command, quoting each value for the
// place it lands in, so the shell reads it as text and never as code.
// This covers one level of shell parsing: commands that parse their input
// again (eval, sh -c, ssh) need their own care.
func substitute(command string, values map[string]value, fish bool) (string, error) {
	var out strings.Builder
	stack := []shellContext{{}}
	comment := false
	heredoc := strings.Contains(strings.ReplaceAll(command, "<<<", ""), "<<")

	for i := 0; i < len(command); i++ {
		ctx := &stack[len(stack)-1]
		c := command[i]

		if m := placeholderStart.FindStringSubmatch(command[i:]); m != nil {
			if v, ok := values[m[1]]; ok {
				text := v.text
				switch {
				case v.asIs || plainValue.MatchString(text):
				case heredoc:
					return "", &ParseError{
						Message:   fmt.Sprintf("cannot safely insert %s into a command that uses <<", m[1]),
						ParamName: m[1],
					}
				case ctx.closer == '`' && strings.ContainsAny(text, "`\\"):
					return "", &ParseError{
						Message:   fmt.Sprintf("cannot safely insert %s inside backticks; use $(...) in the alias", m[1]),
						ParamName: m[1],
					}
				case comment:
					text = strings.NewReplacer("\n", " ", "\r", " ").Replace(text)
				default:
					text = escape(text, ctx.quote, fish)
				}
				out.WriteString(text)
				i += len(m[0]) - 1
				continue
			}
		}

		out.WriteByte(c)
		switch {
		case comment:
			comment = c != '\n'
		case c == '\\' && (ctx.quote != '\'' || fish):
			if i+1 < len(command) {
				i++
				out.WriteByte(command[i])
			}
		case ctx.quote == '\'':
			if c == '\'' {
				ctx.quote = 0
			}
		case c == '$' && i+1 < len(command) && command[i+1] == '(':
			i++
			out.WriteByte('(')
			stack = append(stack, shellContext{closer: ')'})
		case c == '`' && !fish:
			if ctx.closer == '`' {
				stack = stack[:len(stack)-1]
			} else {
				stack = append(stack, shellContext{closer: '`'})
			}
		case ctx.quote == '"':
			if c == '"' {
				ctx.quote = 0
			}
		case c == '\'' || c == '"':
			ctx.quote = c
		case c == '#' && (i == 0 || strings.IndexByte(" \t\n;", command[i-1]) >= 0):
			comment = true
		case c == '(':
			ctx.depth++
		case c == ')':
			if ctx.depth > 0 {
				ctx.depth--
			} else if ctx.closer == ')' {
				stack = stack[:len(stack)-1]
			}
		}
	}

	return out.String(), nil
}

// escape makes text literal inside the given kind of quoting.
func escape(text string, quote byte, fish bool) string {
	// fish reads backslash escapes inside single quotes, POSIX shells do not
	single := strings.NewReplacer(`'`, `'\''`)
	double := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`")
	if fish {
		single = strings.NewReplacer(`\`, `\\`, `'`, `\'`)
		double = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`)
	}

	switch quote {
	case '"':
		return double.Replace(text)
	case '\'':
		return single.Replace(text)
	default:
		return "'" + single.Replace(text) + "'"
	}
}
