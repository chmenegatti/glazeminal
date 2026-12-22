package plugins

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	extism "github.com/extism/go-sdk"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/sys"
)

// MaxPages limita a memória do plugin (64 KiB cada): 64 MiB.
const MaxPages = 1024

type runtime struct{ cache wazero.CompilationCache }

func newRuntime(cacheDir string) *runtime {
	r := &runtime{}
	if cacheDir != "" {
		if c, err := wazero.NewCompilationCacheWithDir(cacheDir); err == nil {
			r.cache = c
		}
	}
	return r
}

// plugin é uma instância Extism (não concorrente: mu).
type plugin struct {
	man   Manifest
	panel map[string][]byte // arquivos do painel, lidos no load (nil sem [panel])
	token string            // rota /p/<token>/ do painel; nova a cada load

	mu     sync.Mutex
	cp     *extism.CompiledPlugin
	inst   *extism.Plugin
	broken bool
	noWasm bool // só de painel: sem instância
}

// fatalError: o plugin não pode mais ser chamado (tempo, memória, pânico).
type fatalError struct{ msg string }

func (e *fatalError) Error() string { return e.msg }

func (r *runtime) start(man Manifest, code []byte, cfg map[string]string) (*plugin, error) {
	ctx := context.Background()
	rc := wazero.NewRuntimeConfig().WithCloseOnContextDone(true).WithMemoryLimitPages(MaxPages)
	if r.cache != nil {
		rc = rc.WithCompilationCache(r.cache)
	}
	// sem rede, sem arquivos, sem env: só o que o plugin recebe
	mf := extism.Manifest{Wasm: []extism.Wasm{extism.WasmData{Data: code, Name: man.Name}},
		Memory: &extism.ManifestMemory{MaxPages: MaxPages}, Config: cfg}
	cp, err := extism.NewCompiledPlugin(ctx, mf, extism.PluginConfig{EnableWasi: true, RuntimeConfig: rc}, nil)
	if err != nil {
		return nil, fmt.Errorf("não compilou: %v", err)
	}
	inst, err := cp.Instance(ctx, extism.PluginInstanceConfig{ModuleConfig: moduleConfig()})
	if err != nil {
		cp.Close(ctx)
		return nil, fmt.Errorf("não iniciou: %v", err)
	}
	p := &plugin{man: man, cp: cp, inst: inst}
	// a primeira chamada inicia o runtime do guest (Go: ~25× uma chamada
	// comum): roda aqui, com folga, e não no prazo curto dos links
	fn, in := "links", []byte(`{"rows":[]}`)
	if !man.Links {
		fn, in = "command", []byte(`{"id":"","selection":""}`)
	}
	if _, err := p.call(fn, in, CommandTimeout); err != nil {
		var fe *fatalError
		if errors.As(err, &fe) {
			p.close()
			return nil, fmt.Errorf("não iniciou: %v", err)
		}
	}
	return p, nil
}

// relógio de verdade: o padrão do wazero é um relógio falso, parado, e o
// guest nunca veria um prazo vencer (nem a hora certa)
func moduleConfig() wazero.ModuleConfig {
	return wazero.NewModuleConfig().WithSysWalltime().WithSysNanotime()
}

// call chama a função fn com tempo máximo d.
func (p *plugin) call(fn string, in []byte, d time.Duration) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.noWasm {
		return nil, errors.New("plugin sem wasm")
	}
	if p.broken || p.inst == nil {
		return nil, &fatalError{"plugin com erro; recarregue os plugins"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	_, out, err := p.inst.CallWithContext(ctx, fn, in)
	if err != nil {
		switch {
		case ctx.Err() != nil:
			return nil, &fatalError{fmt.Sprintf("passou de %v", d)}
		case errors.As(err, new(*sys.ExitError)) || strings.Contains(err.Error(), "module is closed"):
			return nil, &fatalError{"parou: " + err.Error()}
		case strings.Contains(err.Error(), "wasm error:"):
			// trap (memória esgotada, pânico do runtime): o módulo fica
			// inutilizável; a pilha do wasm não interessa a quem lê o aviso
			first, _, _ := strings.Cut(err.Error(), "\n")
			return nil, &fatalError{"parou: " + strings.TrimSpace(first)}
		}
		return nil, errors.New(strings.TrimSpace(err.Error()))
	}
	return out, nil
}

// restart troca a instância por uma nova (mesmo código compilado) depois
// de um erro fatal numa chamada do usuário (painel, paleta): o plugin volta
// a responder em vez de ficar desligado até recarregar.
func (p *plugin) restart() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cp == nil {
		return errors.New("plugin fechado")
	}
	ctx := context.Background()
	if p.inst != nil {
		p.inst.Close(ctx)
		p.inst = nil
	}
	inst, err := p.cp.Instance(ctx, extism.PluginInstanceConfig{ModuleConfig: moduleConfig()})
	if err != nil {
		p.broken = true
		return err
	}
	p.inst, p.broken = inst, false
	return nil
}

func (p *plugin) isBroken() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.broken
}

func (p *plugin) markBroken() (first bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	first = !p.broken
	p.broken = true
	return first
}

func (p *plugin) close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	ctx := context.Background()
	if p.inst != nil {
		p.inst.Close(ctx)
		p.inst = nil
	}
	if p.cp != nil {
		p.cp.Close(ctx)
		p.cp = nil
	}
}
