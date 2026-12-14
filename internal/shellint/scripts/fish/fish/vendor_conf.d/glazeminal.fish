# Glazeminal: shell integration para fish (OSC 133 e OSC 7).
status is-interactive; or exit
set -q __glz_loaded; and exit
set -g __glz_loaded 1
set -g __glz_token $GLAZEMINAL_TOKEN
set -e GLAZEMINAL_TOKEN
# tira o nosso diretório do XDG_DATA_DIRS para não vazar para os filhos
set -l __glz_d (string replace -r '/fish/vendor_conf.d/[^/]*$' '' -- (status filename))
set -gx XDG_DATA_DIRS (string join : -- (string split : -- "$XDG_DATA_DIRS" | string match -v -- $__glz_d))

function __glz_prompt --on-event fish_prompt
    printf '\e]7;file://%s%s\a' (prompt_hostname) (string escape --style=url -- "$PWD")
    printf '\e]133;A\a'
end

function __glz_preexec --on-event fish_preexec
    printf '\e]133;C;glz=%s\a' $__glz_token
end

function __glz_postexec --on-event fish_postexec
    printf '\e]133;D;%s;glz=%s\a' $status $__glz_token
end
