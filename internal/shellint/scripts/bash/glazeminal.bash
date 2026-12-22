# Glazeminal: shell integration para bash. Carregado via --rcfile ou, no
# login, via $ENV com --posix (único jeito de um login de verdade ler um
# arquivo nosso). Carrega os arquivos de sempre e depois marca prompt e
# comandos com OSC 133.
__glz_token="$GLAZEMINAL_TOKEN"
unset GLAZEMINAL_TOKEN
if shopt -qo posix; then
	set +o posix
	if [[ -n "${GLAZEMINAL_BASH_ENV+x}" ]]; then
		ENV="$GLAZEMINAL_BASH_ENV"
		unset GLAZEMINAL_BASH_ENV
	else
		unset ENV
	fi
fi
if shopt -q login_shell; then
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
			builtin printf '\e]133;D;%s;glz=%s\a' "$ret" "$__glz_token"
		fi
		__glz_first=
		return $ret
	}
	# caminho em percent-encoding para o file:// do OSC 7
	__glz_urlenc() {
		local LC_ALL=C s="$1" out= c i
		for ((i = 0; i < ${#s}; i++)); do
			c="${s:i:1}"
			case "$c" in
			[a-zA-Z0-9/._~-]) out+="$c" ;;
			*) builtin printf -v c '%%%02X' "'$c"; out+="${c: -3}" ;;
			esac
		done
		REPLY="$out"
	}
	# roda depois: cwd e início do prompt, na linha onde ele vai aparecer
	__glz_end() {
		local ret=$? REPLY
		__glz_urlenc "$PWD"
		builtin printf '\e]7;file://%s%s\a' "${HOSTNAME:-localhost}" "$REPLY"
		builtin printf '\e]133;A\a'
		return $ret
	}
	if [[ "$(declare -p PROMPT_COMMAND 2>/dev/null)" == "declare -a"* ]]; then
		PROMPT_COMMAND=(__glz_start "${PROMPT_COMMAND[@]}" __glz_end)
	else
		# quebras de linha, não ';': o valor do usuário pode terminar em
		# '# comentário' ou '&'
		PROMPT_COMMAND=$'__glz_start\n'"$PROMPT_COMMAND"$'\n__glz_end'
	fi
	# PS0 sai depois de ler a linha e antes de executar (sem \[ \]: o
	# readline não processa PS0). ESC e BEL de verdade, não \e e \a: um PS0
	# do usuário que termina em barra (o vte.sh termina em ESC \) comeria o
	# \e e a marca sairia crua na tela.
	PS0="${PS0}"$'\e]133;C;glz='"${__glz_token}"$'\a'
fi
