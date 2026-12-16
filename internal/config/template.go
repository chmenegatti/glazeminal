package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// template é o config.toml criado por "Abrir configuração" quando ainda
// não existe: os padrões, todos comentados (carregar dá Default()).
const template = `# Configuração do Glazeminal. Descomente e mude o que quiser: o arquivo é
# aplicado ao salvar. Referência completa: docs/config.md no repositório.

# Comando de cada painel novo. Vazio = $SHELL -l.
# ` + "`" + `glazeminal -- comando` + "`" + ` na linha de comando tem prioridade.
# shell = ""                 # dividido por espaços, sem aspas: para algo complexo, aponte um script

# Linhas de histórico por painel (100–1 000 000).
# scrollback = 10000

# Marcas de prompt/comando em bash, zsh e fish (ver "Shell integration").
# shell_integration = true

# Comando que dura pelo menos isso (segundos) e termina num painel sem foco,
# ou com a janela sem foco, gera notificação. 0 desliga (0–86 400).
# notify_after = 10

# Reabre abas, splits e o diretório de cada painel da última vez (ver
# "Restauração de sessão").
# restore_session = true

# Consulta o GitHub ao abrir, no máximo uma vez por dia, e avisa se houver
# versão nova. Não baixa nada (ver "Atualizações").
# check_updates = true

# Perfil ativo: profiles/<nome>.toml sobrepõe tema, fonte, shell e
# histórico (Ctrl+Shift+, troca). Vazio = sem perfil.
# profile = ""

# [font]
# family = ""                # vazio = pilha padrão (JetBrains Mono, Nerd Fonts, DejaVu Sans Mono…)
# size = 14                  # 6–72; Ctrl+= / Ctrl+- / Ctrl+0 partem daqui
# line_height = 1.2          # 0,8–3
# padding = 0                # margem em px em volta da área dos painéis (0–100)
# ligatures = false          # ligaduras da fonte (->, =>, !=)

# [theme]
# name = "glazeminal"        # ver lista abaixo

# [cursor]
# style = "block"            # block | underline | bar
# blink = true

# [keys]
# ação = "tecla" ou ["tecla", "outra"]; "" desliga
# split_right = ["ctrl+alt+r", "ctrl+shift+e"]
# split_down = ["ctrl+alt+d", "ctrl+shift+o"]
`

// EnsureFile devolve dir/config.toml, criando-o com os padrões comentados
// (arquivo 0600, diretório 0700) se ainda não existir. Nunca sobrescreve.
func EnsureFile(dir string) (string, error) {
	p := filepath.Join(dir, "config.toml")
	if _, err := os.Stat(p); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return p, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return p, nil
	}
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(template); err != nil {
		f.Close()
		return "", err
	}
	return p, f.Close()
}
