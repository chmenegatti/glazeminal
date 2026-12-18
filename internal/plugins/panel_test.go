package plugins

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const panelToml = "api = 1\nname = \"tp\"\nversion = \"0.1.0\"\npermissions = [\"ui.panel\"]\n" +
	"[panel]\ntitle = \"Teste\"\nentry = \"panel/index.html\"\nwidth = 500\n"

// testplug com painel: panel/index.html, panel/glz.js (real, perde do
// virtual) e panel/sub/a.css
func (e *env) installPanel(name string) {
	e.t.Helper()
	e.install("testplug", name, strings.Replace(panelToml, `"tp"`, `"`+name+`"`, 1))
	d := filepath.Join(e.dir, name, "panel")
	os.MkdirAll(filepath.Join(d, "sub"), 0o755)
	os.WriteFile(filepath.Join(d, "index.html"), []byte("<p>"+name+"</p>"), 0o644)
	os.WriteFile(filepath.Join(d, "glz.js"), []byte("falso"), 0o644)
	os.WriteFile(filepath.Join(d, "sub", "a.css"), []byte("p{}"), 0o644)
}

// panels do último Publish
func (e *env) panels() []PanelRef {
	e.t.Helper()
	ps, _ := e.last()["panels"].([]PanelRef)
	return ps
}

func get(t *testing.T, h http.Handler, path string) (int, string, http.Header) {
	t.Helper()
	r := httptest.NewRequest("GET", "http://127.0.0.1:4321"+path, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	b, _ := io.ReadAll(w.Result().Body)
	return w.Code, string(b), w.Result().Header
}

func TestPanelHandler(t *testing.T) {
	e := newEnv(t)
	e.installPanel("tp")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	ps := e.panels()
	if len(ps) != 1 || ps[0].Plugin != "tp" || ps[0].Title != "Teste" || ps[0].Width != 500 || ps[0].Height != 360 {
		t.Fatalf("panels: %+v", ps)
	}
	u := ps[0].URL
	if !strings.HasPrefix(u, "/p/") || !strings.HasSuffix(u, "/index.html") {
		t.Fatalf("url %q", u)
	}
	base := strings.TrimSuffix(u, "index.html")
	h := m.PanelHandler()

	code, body, hd := get(t, h, u)
	if code != 200 || body != "<p>tp</p>" {
		t.Fatalf("%d %q", code, body)
	}
	csp := "default-src 'none'; script-src http://127.0.0.1:4321" + base + "; style-src http://127.0.0.1:4321" + base +
		" 'unsafe-inline'; img-src http://127.0.0.1:4321" + base + " data:; font-src http://127.0.0.1:4321" + base +
		"; connect-src 'none'; form-action 'none'; frame-src 'none'; base-uri 'none'; sandbox allow-scripts"
	if hd.Get("Content-Security-Policy") != csp || hd.Get("X-Content-Type-Options") != "nosniff" ||
		hd.Get("Cache-Control") != "no-store" || !strings.HasPrefix(hd.Get("Content-Type"), "text/html") {
		t.Fatalf("cabeçalhos: %v", hd)
	}
	if code, body, hd := get(t, h, base+"glz.js"); code != 200 || body == "falso" || !strings.Contains(hd.Get("Content-Type"), "javascript") {
		t.Fatalf("glz.js: %d %q %v", code, body, hd)
	}
	if code, body, _ := get(t, h, base+"sub/a.css"); code != 200 || body != "p{}" {
		t.Fatalf("css: %d %q", code, body)
	}
	for _, p := range []string{base + "../../etc/passwd", base + "%2e%2e/plugin.toml", base + "nada", base + "sub/",
		"/p/outro/index.html", "/p/", base + "plugin.wasm"} {
		if code, _, _ := get(t, h, p); code != 404 {
			t.Errorf("%s: %d", p, code)
		}
	}

	// trocar no disco depois do load não muda o servido
	os.WriteFile(filepath.Join(e.dir, "tp", "panel", "index.html"), []byte("<p>novo</p>"), 0o644)
	if _, body, _ := get(t, h, u); body != "<p>tp</p>" {
		t.Fatalf("lido do disco: %q", body)
	}
	// recarregar: token novo, o velho 404, e o plugin volta a pedir permissão
	m.Load()
	if code, _, _ := get(t, h, u); code != 404 {
		t.Fatalf("token velho: %d", code)
	}
	if len(e.panels()) != 0 || len(pendingNames(e.last())) != 1 {
		t.Fatalf("pendente não aparece: %+v", e.last())
	}
}

func TestPanelPendingNotServed(t *testing.T) {
	e := newEnv(t)
	e.installPanel("tp")
	m := e.manager(nil)
	m.Load()
	if len(e.panels()) != 0 {
		t.Fatal("painel de plugin pendente publicado")
	}
}

func TestPanelTokensDiffer(t *testing.T) {
	e := newEnv(t)
	e.installPanel("aa")
	e.installPanel("bb")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	ps := e.panels()
	if len(ps) != 2 || ps[0].URL == ps[1].URL || len(strings.Split(ps[0].URL, "/")[2]) != 32 {
		t.Fatalf("%+v", ps)
	}
	h := m.PanelHandler()
	// token de aa com arquivo de bb não serve o de bb
	if _, body, _ := get(t, h, ps[0].URL); body != "<p>aa</p>" {
		t.Fatal(body)
	}
}

func TestPanelUIState(t *testing.T) {
	e := newEnv(t)
	e.installPanel("tp")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	if err := m.SavePanelUI("tp", PanelUI{X: 10, Y: 20, W: 600, H: 300}); err != nil {
		t.Fatal(err)
	}
	m.SavePanelUI("tp", PanelUI{X: 11, Y: 21, W: 100, H: 50}) // abaixo do mínimo
	m2 := e.manager(nil)
	m2.Load()
	ps := e.panels()
	if len(ps) != 1 || ps[0].X == nil || *ps[0].X != 11 || *ps[0].Y != 21 || ps[0].Width != 240 || ps[0].Height != 160 {
		t.Fatalf("%+v", ps)
	}
	if err := m.SavePanelUI("../x", PanelUI{}); err == nil {
		t.Fatal("nome inválido aceito")
	}
}

// sem a guarda de navegação da janela, painel nenhum carrega
func TestDisablePanels(t *testing.T) {
	e := newEnv(t)
	e.installPanel("tp")
	m := e.manager(nil)
	m.Load()
	e.allowAll(m)
	u := e.panels()[0].URL
	m.DisablePanels("guarda de navegação não instalada")
	if ps := e.panels(); len(ps) != 0 {
		t.Fatalf("panels: %+v", ps)
	}
	if code, _, _ := get(t, m.PanelHandler(), u); code != 404 {
		t.Fatalf("código %d", code)
	}
	if errs := e.last()["errors"].([]string); len(errs) != 1 || !strings.Contains(errs[0], "painéis de plugin desligados") {
		t.Fatalf("erros: %v", errs)
	}
}
