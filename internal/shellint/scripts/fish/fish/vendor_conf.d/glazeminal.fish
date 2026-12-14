# Glazeminal: shell integration para fish (OSC 133 e OSC 7).
status is-interactive; or exit
set -q __glz_loaded; and exit
set -g __glz_loaded 1

function __glz_prompt --on-event fish_prompt
    printf '\e]7;file://%s%s\a' (prompt_hostname) (string escape --style=url -- "$PWD")
    printf '\e]133;A\a'
end

function __glz_preexec --on-event fish_preexec
    printf '\e]133;C\a'
end

function __glz_postexec --on-event fish_postexec
    printf '\e]133;D;%s\a' $status
end
