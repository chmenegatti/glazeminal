// Plugin fmt: comandos da paleta que formatam ou decodificam a seleção.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Run executa o comando id sobre a seleção sel: o texto para copiar e o
// aviso. now e loc entram para o teste.
func Run(id, sel string, now time.Time, loc *time.Location) (string, string, error) {
	sel = strings.TrimSpace(sel)
	if sel == "" {
		return "", "", errors.New("selecione um texto antes")
	}
	switch id {
	case "json":
		s, err := indent([]byte(sel))
		if err != nil {
			return "", "", fmt.Errorf("não é JSON: %v", err)
		}
		return s, "JSON formatado copiado", nil
	case "jwt":
		parts := strings.Split(sel, ".")
		if len(parts) < 2 {
			return "", "", errors.New("não é um JWT")
		}
		var out []string
		for _, p := range parts[:2] {
			b, err := b64(p)
			if err != nil {
				return "", "", errors.New("não é um JWT")
			}
			s, err := indent(b)
			if err != nil {
				return "", "", errors.New("não é um JWT")
			}
			out = append(out, s)
		}
		return strings.Join(out, "\n"), "JWT decodificado copiado (assinatura não conferida)", nil
	case "time":
		if n, err := strconv.ParseInt(sel, 10, 64); err == nil {
			t := time.Unix(n, 0)
			if n > 1e12 || n < -1e12 {
				t = time.UnixMilli(n)
			}
			s := t.In(loc).Format(time.RFC3339)
			return s, s + " copiado", nil
		}
		t, err := time.Parse(time.RFC3339, sel)
		if err != nil {
			return "", "", errors.New("não é timestamp nem data ISO")
		}
		s := strconv.FormatInt(t.Unix(), 10)
		return s, s + " copiado", nil
	case "base64":
		b, err := b64(sel)
		if err != nil {
			return "", "", errors.New("não é base64")
		}
		return string(b), "texto decodificado copiado", nil
	}
	return "", "", fmt.Errorf("comando desconhecido: %s", id)
}

func indent(b []byte) (string, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, b, "", "  "); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// b64 aceita base64 padrão ou URL-safe, com ou sem padding.
func b64(s string) ([]byte, error) {
	s = strings.TrimRight(s, "=")
	if b, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}
