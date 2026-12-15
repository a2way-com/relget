package cli

import (
	"fmt"
	"io"
)

const bashCompletion = `_relget() {
  local cur="${COMP_WORDS[COMP_CWORD]}"
  local cmd="${COMP_WORDS[1]}"
  case "$cmd" in
    install)
      COMPREPLY=( $(compgen -W "--asset --exe --bin --no-link" -- "$cur") ) ;;
    list|ls)
      COMPREPLY=( $(compgen -W "--json" -- "$cur") ) ;;
    update|upgrade)
      COMPREPLY=( $(compgen -W "--dry-run" -- "$cur") ) ;;
    completions)
      COMPREPLY=( $(compgen -W "bash zsh fish" -- "$cur") ) ;;
    *)
      COMPREPLY=( $(compgen -W "install list uninstall update path version completions help" -- "$cur") ) ;;
  esac
}
complete -F _relget relget
`

const zshCompletion = `#compdef relget
_relget() {
  local -a commands
  commands=(install list uninstall update path version completions help)
  if (( CURRENT == 2 )); then
    _describe 'command' commands
    return
  fi
  case $words[2] in
    install)        compadd -- --asset --exe --bin --no-link ;;
    list|ls)        compadd -- --json ;;
    update|upgrade) compadd -- --dry-run ;;
    completions)    compadd -- bash zsh fish ;;
  esac
}
_relget "$@"
`

const fishCompletion = `complete -c relget -f
complete -c relget -n "not __fish_seen_subcommand_from install list uninstall update path version completions help" -a "install list uninstall update path version completions help"
complete -c relget -n "__fish_seen_subcommand_from install" -a "--asset --exe --bin --no-link"
complete -c relget -n "__fish_seen_subcommand_from list ls" -a "--json"
complete -c relget -n "__fish_seen_subcommand_from update upgrade" -a "--dry-run"
complete -c relget -n "__fish_seen_subcommand_from completions" -a "bash zsh fish"
`

// completions prints a shell completion script.
func completions(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(errOut, "relget: completions bash|zsh|fish")
		return 1
	}
	switch args[0] {
	case "bash":
		fmt.Fprint(out, bashCompletion)
	case "zsh":
		fmt.Fprint(out, zshCompletion)
	case "fish":
		fmt.Fprint(out, fishCompletion)
	default:
		fmt.Fprintf(errOut, "relget: unknown shell %q (bash|zsh|fish)\n", args[0])
		return 1
	}
	return 0
}
