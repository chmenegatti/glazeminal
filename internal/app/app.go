// Package app liga a janela Glaze, a ponte e o workspace de painéis.
package app

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/chmenegatti/glazeminal/assets/icons"
	"github.com/chmenegatti/glazeminal/internal/bridge"
	"github.com/chmenegatti/glazeminal/internal/catalog"
	"github.com/chmenegatti/glazeminal/internal/config"
	"github.com/chmenegatti/glazeminal/internal/media"
	"github.com/chmenegatti/glazeminal/internal/mpris"
	"github.com/chmenegatti/glazeminal/internal/navguard"
	"github.com/chmenegatti/glazeminal/internal/notify"
	"github.com/chmenegatti/glazeminal/internal/opener"
	"github.com/chmenegatti/glazeminal/internal/player"
	"github.com/chmenegatti/glazeminal/internal/plugins"
	"github.com/chmenegatti/glazeminal/internal/radio"
	"github.com/chmenegatti/glazeminal/internal/state"
	"github.com/chmenegatti/glazeminal/internal/update"
	"github.com/chmenegatti/glazeminal/internal/workspace"
	"github.com/chmenegatti/glazeminal/ui"
	"github.com/crgimenes/glaze"
)

type Options struct {
	Debug bool
	Cmd   []string // vazio = $SHELL -l
	Query string   // parâmetros da página, ex.: perf=1&desync=1
	// Version é a versão do binário ("dev" ou vazio = sem verificação de
	// atualizações)
	Version string
}

// Assets devolve o front compilado, com index.html na raiz.
func Assets() fs.FS {
	sub, err := fs.Sub(ui.Dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

// Serve sobe a ponte com o workspace de painéis, sem janela (a janela, ou
// tools/webrun para testar num navegador).
// st guarda a sessão entre aberturas (nil = sem restauração); files são os
// diálogos de arquivo da janela (nil = sem diálogo, como no webrun); ver é
// a versão do binário, para a verificação de atualizações. Só a janela dona
// da sessão (st != nil) verifica ao abrir e grava o horário da consulta.
func Serve(ctx context.Context, cmd []string, st workspace.StateStore, files workspace.FileDialogs, onTitle func(string), onQuit func(), ver string) (*bridge.Server, *workspace.Workspace, error) {
	if ver == "" {
		ver = "dev"
	}
	owner := st != nil
	check := checkFunc(update.Checker{Current: ver, API: os.Getenv("GLAZEMINAL_UPDATE_API")}, state.Dir(), owner, time.Now)
	reg := &media.Registry{} // visualização rápida: o workspace monta, a ponte serve
	// mini-player: estado no Go, som na tela; rádio pelo repasse (mesma
	// origem para o espectro) e músicas por um registro próprio
	ua := "Glazeminal/" + ver
	music := &media.Registry{}
	videos := &media.Registry{}
	gfx := &media.Store{}     // imagens da saída (iTerm2, Sixel, Kitty)
	inline := &media.Inline{} // vídeo, áudio e HTML na saída (rota aberta, chave por posição)
	relay := &radio.Relay{UA: ua}
	cat := &radio.Catalog{UA: ua}
	var ws *workspace.Workspace
	pl := player.New(player.Options{
		Send:   func(v any) { ws.SendControl(v) },
		Search: cat.Search,
		Click:  func(uuid string) { cat.Click(context.Background(), uuid) },
		Relay:  relay, Music: music, Videos: videos,
		Store: player.Store{Path: filepath.Join(state.Dir(), "player.json")},
		MPRIS: func(c mpris.Controller) (player.MPRISServer, error) {
			addr, err := notify.SessionAddress()
			if err != nil {
				return nil, err
			}
			return mpris.Start(addr, c)
		},
		CheckURL: radio.CheckURL,
	})
	relay.OnTitle = pl.Title
	// plugins: em toda janela; carregam em segundo plano (compilar leva
	// meio segundo na primeira vez)
	plg := plugins.New(plugins.Options{
		Dir: plugins.Dir(), StatePath: filepath.Join(state.Dir(), "plugins.json"),
		CacheDir: plugins.CacheDir(), Version: ver, DataDir: plugins.DataDir(), Catalog: catalog.FS(),
		Send:   func(v any) { ws.SendControl(v) },
		OnLoad: func() { ws.RefreshLinks() },
	})
	ws = workspace.New(workspace.Options{
		Cmd: cmd, Out: func([]byte) {}, // trocado pela conexão abaixo
		OnTitle: onTitle, OnQuit: onQuit,
		Notify: notify.Send, Open: opener.Open,
		State: st, ConfigDir: config.Dir(), Files: files,
		CheckUpdate: check, Media: reg, Gfx: gfx, Player: pl, Plugins: plg,
		Inline: inline, HasMpv: hasMpv(), OpenMpv: openMpv,
	})
	// config: padrões se faltar ou estiver quebrada; erro e avisos na janela
	dir := config.Dir()
	hadGood := false
	apply := func(l config.Loaded, err error) {
		if err != nil {
			log.Printf("glazeminal: %v", err)
			ws.Notice(configErrorNotice(err, hadGood))
			return
		}
		hadGood = true
		ws.Apply(l)
		plg.SetConfig(l.Config.Plugins)
		ws.Notice(strings.Join(l.Warnings, "\n"))
	}
	l, err := config.Load(dir)
	if err != nil {
		ws.Apply(config.Fallback())
	}
	apply(l, err)
	checkOn := autoCheckOn(l, err)
	// verificação de atualizações ao abrir: em segundo plano, nunca segura
	// a janela; a opção vale como estava ao abrir
	go autoCheck(ctx, checkOn, owner, state.Dir(), check, time.Now, ws.UpdateResult)
	go plg.Load()
	go plg.Watch(ctx)
	// dados de plugin mudados (outra janela): o painel aberto recarrega
	go plugins.Storage{Dir: plugins.DataDir()}.Watch(ctx, func(name string, keys []string) {
		ws.SendControl(map[string]any{"t": "plugin-storage", "name": name, "keys": keys})
	})
	go func() {
		if err := config.Watch(ctx, dir, apply, nil); err != nil {
			log.Printf("glazeminal: vigiar %s: %v", dir, err)
		}
	}()
	routes := map[string]http.Handler{"media": reg, "music": music, "radio": relay, "video": videos, "gfx": gfx}
	srv, err := bridge.NewServer(Assets(), routes, func(c *bridge.Conn) {
		// a primeira conexão e as de página recarregada ligam o front às
		// mesmas sessões; o primeiro resize cria a primeira aba
		ws.Reattach(func(b []byte) { c.Send(b) })
		for {
			m, err := c.Recv()
			if err != nil {
				return
			}
			if m.T == "perf" { // ?perf=1: medição do front, por segundo
				log.Printf("perf %s", m.Text)
				continue
			}
			ws.Handle(m)
		}
	}, map[string]http.Handler{"p": plg.PanelHandler(), "inline": inline})
	if err != nil {
		ws.Close()
		return nil, nil, err
	}
	return srv, ws, nil
}

// Run abre a janela e bloqueia até ela fechar.
func Run(opts Options) error {
	w, err := glaze.New(opts.Debug)
	if err != nil {
		return err
	}
	defer w.Destroy()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv, ws, err := Serve(ctx, opts.Cmd, openState(opts.Cmd), glazeFiles{w},
		func(t string) { w.Dispatch(func() { w.SetTitle(t) }) },
		func() { w.Dispatch(w.Terminate) }, opts.Version)
	if err != nil {
		return err
	}
	defer srv.Close()
	defer ws.Close()

	// macOS: ícone do Dock. Linux e Windows: vem do .desktop / do executável
	// (glaze devolve ErrIconUnsupported), então o erro é ignorado.
	_ = glaze.SetAppIcon(icons.PNG256)
	w.SetTitle("Glazeminal")
	w.SetSize(1000, 700, glaze.HintNone)
	u := srv.URL()
	if opts.Query != "" {
		u += "?" + opts.Query
	}
	w.Navigate(u)
	// painel de plugin (iframe) não navega para fora; o vídeo do YouTube
	// do player é a exceção
	if err := navguard.Install(w.Window(), navguard.Rule{Origin: srv.Origin(), Extra: []string{"www.youtube-nocookie.com"}}, log.Printf); err != nil {
		log.Printf("glazeminal: %v", err)
		ws.DisablePanels(err.Error()) // sem guarda, painel poderia mandar dados para fora
	}
	w.Run()
	return nil
}

// configErrorNotice é o aviso de uma config que não carregou: depois de
// uma config boa ela continua valendo; na partida, valem os padrões.
func configErrorNotice(err error, hadGood bool) string {
	if hadGood {
		return err.Error() + "\n(mantida a configuração anterior)"
	}
	return err.Error() + "\n(usando os padrões)"
}

// openState abre o arquivo da sessão para a restauração. Com -- cmd não há
// sessão a restaurar nem a gravar; outra instância aberta fica com o lock e
// esta segue sem restauração. O lock é solto quando o processo termina.
func openState(cmd []string) workspace.StateStore {
	if len(cmd) > 0 {
		return nil
	}
	st, err := state.Open(state.Dir())
	if err != nil {
		if errors.Is(err, state.ErrLocked) {
			log.Printf("glazeminal: outra janela restaura a sessão; esta abre sem restaurar")
		} else {
			log.Printf("glazeminal: sessão: %v", err)
		}
		return nil
	}
	return st
}

// glazeFiles liga os diálogos de arquivo do workspace aos da janela Glaze
// (chamados de uma goroutine do workspace, nunca da thread de UI).
type glazeFiles struct{ w glaze.WebView }

func (g glazeFiles) OpenFile(title string, exts []string) (string, error) {
	return g.w.OpenFile(glaze.FileDialogOptions{Title: title, Filters: themeFilters(exts)})
}

// themeFilters põe "Todos" primeiro: os temas do Ghostty não têm extensão.
func themeFilters(exts []string) []glaze.FileFilter {
	return []glaze.FileFilter{{Name: "Todos", Extensions: []string{"*"}}, {Name: "Temas", Extensions: exts}}
}

func (g glazeFiles) SaveFile(title, filename string) (string, error) {
	return g.w.SaveFile(glaze.FileDialogOptions{Title: title, Filename: filename})
}

func hasMpv() bool {
	_, err := exec.LookPath("mpv")
	return err == nil
}

// openMpv abre target (caminho ou link) no mpv, sem esperar ele fechar.
// Só sai de um pedido explícito (glz video --mpv, botão Abrir no mpv).
func openMpv(target string) error {
	path, err := exec.LookPath("mpv")
	if err != nil {
		return errors.New("mpv não encontrado no PATH")
	}
	cmd := exec.Command(path, "--", target)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
