package input

import (
	"strings"

	"github.com/chmenegatti/glazeminal/internal/screen"
)

var (
	markerCleaner  = strings.NewReplacer("\x1b[200~", "", "\x1b[201~", "")
	newlineCleaner = strings.NewReplacer("\r\n", "\r", "\n", "\r")
)

// EncodePaste prepara texto colado. Remove marcadores de bracketed paste
// do conteúdo (senão o texto colado poderia "sair" do modo e executar
// comandos) e converte quebras de linha para CR.
func EncodePaste(text string, m screen.Modes) []byte {
	// repete até estabilizar: tirar um marcador aninhado pode montar outro
	clean := text
	for {
		next := markerCleaner.Replace(clean)
		if next == clean {
			break
		}
		clean = next
	}
	clean = newlineCleaner.Replace(clean)
	if m.BracketedPaste {
		return []byte("\x1b[200~" + clean + "\x1b[201~")
	}
	return []byte(clean)
}

// EncodeFocus relata ganho/perda de foco quando o modo 1004 está ligado.
func EncodeFocus(in bool, m screen.Modes) []byte {
	if !m.FocusEvents {
		return nil
	}
	if in {
		return []byte("\x1b[I")
	}
	return []byte("\x1b[O")
}
