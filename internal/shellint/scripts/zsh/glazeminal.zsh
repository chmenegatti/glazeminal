# Glazeminal: shell integration para zsh.
# __glz_status fica primeiro nos precmd (pega o $? do comando) e __glz_prompt
# por último (marca o prompt depois que temas como p10k/oh-my-posh rodaram).
[[ -n "$__glz_loaded" ]] && return
__glz_loaded=1
__glz_ran=

__glz_status() {
	local ret=$?
	if [[ -n "$__glz_ran" ]]; then
		builtin printf '\e]133;D;%s;glz=%s\a' "$ret" "$__glz_token"
		__glz_ran=
	fi
	return $ret
}

__glz_prompt() {
	builtin printf '\e]7;file://%s%s\a' "${HOST:-localhost}" "$(__glz_urlenc "$PWD")"
	builtin printf '\e]133;A\a'
	# mantém a ordem mesmo se o .zshrc registrou hooks depois de nós
	precmd_functions=(__glz_status ${precmd_functions:#(__glz_status|__glz_prompt)} __glz_prompt)
}

# caminho em percent-encoding para o file:// do OSC 7
__glz_urlenc() {
	emulate -L zsh
	local LC_ALL=C s="$1" out= c i
	for ((i = 1; i <= ${#s}; i++)); do
		c="${s[i]}"
		if [[ "$c" == [a-zA-Z0-9/._~-] ]]; then
			out+="$c"
		else
			out+=$(builtin printf '%%%02X' "'$c")
		fi
	done
	builtin print -rn -- "$out"
}

__glz_preexec() {
	__glz_ran=1
	builtin printf '\e]133;C;glz=%s\a' "$__glz_token"
}

autoload -Uz add-zsh-hook
add-zsh-hook preexec __glz_preexec
precmd_functions=(__glz_status ${precmd_functions:#__glz_status})
# Primeiro prompt: o .zshrc ainda não registrou os hooks dele, então
# __glz_prompt entra pelo sched, que roda depois de todos os precmd; ele
# mesmo se põe por último nos precmd para os prompts seguintes.
if zmodload zsh/sched 2>/dev/null; then
	sched +0 __glz_prompt
else
	add-zsh-hook precmd __glz_prompt
fi
