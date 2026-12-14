# Glazeminal: devolve o ZDOTDIR do usuário, carrega o .zshenv dele e
# registra a shell integration (OSC 133 e OSC 7).
__glz_dir=${${(%):-%x}:A:h}
typeset -g __glz_token="$GLAZEMINAL_TOKEN"
unset GLAZEMINAL_TOKEN
if [[ -n "$GLAZEMINAL_ZDOTDIR" && "$GLAZEMINAL_ZDOTDIR" != "$HOME" ]]; then
	ZDOTDIR="$GLAZEMINAL_ZDOTDIR"
else
	unset ZDOTDIR
fi
unset GLAZEMINAL_ZDOTDIR
[[ -r "${ZDOTDIR:-$HOME}/.zshenv" ]] && builtin source "${ZDOTDIR:-$HOME}/.zshenv"
[[ -o interactive ]] && builtin source "$__glz_dir/glazeminal.zsh"
unset __glz_dir
