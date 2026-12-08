package cmd

import (
	"fmt"
	"io"
	"strings"
)

// The code below lets an open terminal pick up aliases that were added or
// removed (in the web UI, with "al add", or from another terminal). Before a
// prompt the shell compares a checksum of the config files and runs "al init"
// again only when it changed.

// writeForget removes the functions an earlier "al init" defined, so removed
// aliases disappear on reload.
func writeForget(w io.Writer, shell string) {
	switch shell {
	case "fish":
		fmt.Fprintln(w, "for _al_name in $_aliasly_names; functions -e $_al_name; end")
	case "zsh":
		fmt.Fprintln(w, `for _al_name in ${=_aliasly_names}; do unfunction "$_al_name" 2>/dev/null; done`)
	default:
		fmt.Fprintln(w, `for _al_name in $_aliasly_names; do unset -f "$_al_name"; done`)
	}
}

// writeReloadHook records what was defined and installs the check.
// Names must already have passed config.ValidateName.
func writeReloadHook(w io.Writer, shell, alPath string, watched, names []string) {
	list := strings.Join(names, " ")

	if shell == "fish" {
		files := quoteAll(watched, strings.NewReplacer(`\`, `\\`, `'`, `\'`))
		fmt.Fprintf(w, `set -g _aliasly_names %s
set -g _aliasly_stamp (cat %s 2>/dev/null | cksum | string collect)
function _aliasly_reload --on-event fish_prompt
    set -l now (cat %s 2>/dev/null | cksum | string collect)
    test "$now" = "$_aliasly_stamp"; or "%s" init | source
end
`, list, files, files, alPath)
		return
	}

	files := quoteAll(watched, strings.NewReplacer("'", `'\''`))
	fmt.Fprintf(w, `_aliasly_names='%s'
_aliasly_stamp="$(cat %s 2>/dev/null | cksum)"
_aliasly_reload() {
  local last=$?
  if [ "$(cat %s 2>/dev/null | cksum)" != "$_aliasly_stamp" ]; then eval "$("%s" init)"; fi
  return $last
}
`, list, files, files, alPath)

	if shell == "zsh" {
		// preexec also catches a change made while the prompt was waiting
		fmt.Fprintln(w, `autoload -Uz add-zsh-hook
add-zsh-hook precmd _aliasly_reload
add-zsh-hook preexec _aliasly_reload`)
		return
	}
	fmt.Fprintln(w, `case "$PROMPT_COMMAND" in
  *_aliasly_reload*) ;;
  *) PROMPT_COMMAND="_aliasly_reload${PROMPT_COMMAND:+;$PROMPT_COMMAND}" ;;
esac`)
}

// quoteAll single-quotes each path and joins them with spaces.
func quoteAll(paths []string, escape *strings.Replacer) string {
	quoted := make([]string, len(paths))
	for i, p := range paths {
		quoted[i] = "'" + escape.Replace(p) + "'"
	}
	return strings.Join(quoted, " ")
}
