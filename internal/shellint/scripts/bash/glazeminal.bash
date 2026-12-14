# Glazeminal: shell integration para bash (carregado via --rcfile).
# Carrega os arquivos de sempre e depois marca prompt e comandos com OSC 133.
if [[ -n "$GLAZEMINAL_BASH_LOGIN" ]]; then
	unset GLAZEMINAL_BASH_LOGIN
	[[ -r /etc/profile ]] && builtin source /etc/profile
	for __glz_f in ~/.bash_profile ~/.bash_login ~/.profile; do
		if [[ -r "$__glz_f" ]]; then
			builtin source "$__glz_f"
			break
		fi
	done
	unset __glz_f
else
	[[ -r /etc/bash.bashrc ]] && builtin source /etc/bash.bashrc
	[[ -r ~/.bashrc ]] && builtin source ~/.bashrc
fi

if [[ $- == *i* && -z "$__glz_loaded" ]]; then
	__glz_loaded=1
	__glz_first=1
	# roda antes do PROMPT_COMMAND do usuário: fecha o comando anterior
	__glz_start() {
		local ret=$?
		if [[ -z "$__glz_first" ]]; then
			builtin printf '\e]133;D;%s\a' "$ret"
		fi
		__glz_first=
		return $ret
	}
	# roda depois: cwd e início do prompt, na linha onde ele vai aparecer
	__glz_end() {
		local ret=$?
		builtin printf '\e]7;file://%s%s\a' "${HOSTNAME:-localhost}" "$PWD"
		builtin printf '\e]133;A\a'
		return $ret
	}
	if [[ "$(declare -p PROMPT_COMMAND 2>/dev/null)" == "declare -a"* ]]; then
		PROMPT_COMMAND=(__glz_start "${PROMPT_COMMAND[@]}" __glz_end)
	else
		__glz_pc="$PROMPT_COMMAND"
		while [[ "$__glz_pc" =~ [[:space:]\;]$ ]]; do __glz_pc="${__glz_pc%?}"; done
		PROMPT_COMMAND="__glz_start;${__glz_pc:+$__glz_pc;}__glz_end"
		unset __glz_pc
	fi
	# PS0 sai depois de ler a linha e antes de executar
	PS0="${PS0}\[\e]133;C\a\]"
fi
