package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chmenegatti/glazeminal/internal/config"
	"github.com/chmenegatti/glazeminal/internal/update"
)

func fixedNow() time.Time { return time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC) }

func TestAutoCheckSkips(t *testing.T) {
	dir := t.TempDir()
	calls := 0
	check := func(context.Context) update.Result {
		calls++
		return update.Result{State: update.StateAvailable, Version: "0.2.0"}
	}
	pub := func(update.Result, bool) { t.Fatal("não devia publicar") }
	autoCheck(context.Background(), false, true, dir, check, fixedNow, pub) // desligado
	autoCheck(context.Background(), true, false, dir, check, fixedNow, pub) // não é dona da sessão
	update.SaveCheck(dir, fixedNow().Add(-time.Hour))
	autoCheck(context.Background(), true, true, dir, check, fixedNow, pub) // consultou há 1 h
	if calls != 0 {
		t.Fatalf("consultou %d vezes", calls)
	}
}

func TestAutoCheckPublishesToast(t *testing.T) {
	var got []update.Result
	var toasts []bool
	check := func(context.Context) update.Result {
		return update.Result{State: update.StateAvailable, Version: "0.2.0"}
	}
	autoCheck(context.Background(), true, true, t.TempDir(), check, fixedNow, func(r update.Result, toast bool) {
		got, toasts = append(got, r), append(toasts, toast)
	})
	if len(got) != 1 || got[0].Version != "0.2.0" || !toasts[0] {
		t.Fatalf("%+v %v", got, toasts)
	}
}

func TestAutoCheckLatestNoToast(t *testing.T) {
	var toasts []bool
	check := func(context.Context) update.Result { return update.Result{State: update.StateLatest} }
	autoCheck(context.Background(), true, true, t.TempDir(), check, fixedNow, func(_ update.Result, toast bool) {
		toasts = append(toasts, toast)
	})
	if len(toasts) != 1 || toasts[0] {
		t.Fatalf("%v", toasts)
	}
}

func TestAutoCheckErrorSilent(t *testing.T) {
	check := func(context.Context) update.Result {
		return update.Result{State: update.StateError, Error: update.ErrText}
	}
	autoCheck(context.Background(), true, true, t.TempDir(), check, fixedNow, func(update.Result, bool) {
		t.Fatal("erro na automática não vai à tela")
	})
}

func TestCheckFuncSavesOnlyOwnerAndOK(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"tag_name":"v0.2.0"}]`))
	}))
	defer ok.Close()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer bad.Close()

	dir := t.TempDir()
	f := checkFunc(update.Checker{API: ok.URL, Current: "0.1.0"}, dir, true, fixedNow)
	if r := f(context.Background()); r.State != update.StateAvailable {
		t.Fatalf("%+v", r)
	}
	if last, saved := update.LastCheck(dir); !saved || !last.Equal(fixedNow()) {
		t.Fatalf("dona com sucesso não gravou: %v %v", last, saved)
	}

	other := t.TempDir()
	checkFunc(update.Checker{API: ok.URL, Current: "0.1.0"}, other, false, fixedNow)(context.Background())
	if _, saved := update.LastCheck(other); saved {
		t.Fatal("janela que não é dona gravou")
	}

	failed := t.TempDir()
	checkFunc(update.Checker{API: bad.URL, Current: "0.1.0"}, failed, true, fixedNow)(context.Background())
	if _, saved := update.LastCheck(failed); saved {
		t.Fatal("falha gravou horário")
	}
}

// config quebrada não liga a consulta: quem desligou check_updates e errou
// outra linha não consulta o GitHub.
func TestAutoCheckOn(t *testing.T) {
	on := config.Default()
	off := config.Default()
	off.CheckUpdates = false
	if !autoCheckOn(config.Loaded{Config: on}, nil) {
		t.Fatal("ligada")
	}
	if autoCheckOn(config.Loaded{Config: off}, nil) {
		t.Fatal("desligada")
	}
	if autoCheckOn(config.Loaded{Config: on}, errors.New("linha 3: sintaxe")) {
		t.Fatal("config com erro não deveria consultar")
	}
}
