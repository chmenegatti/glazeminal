//go:build linux

package navguard

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// tipos do WebKitPolicyDecisionType
const (
	decisionNavigation = 0
	decisionNewWindow  = 1
)

var (
	loadOnce sync.Once
	loadErr  error

	gtkWindowGetChild  func(uintptr) uintptr
	gtkOverlayGetChild func(uintptr) uintptr
	gtkBinGetChild     func(uintptr) uintptr
	gTypeIsA           func(instance, gtype uintptr) bool
	gSignalConnectData func(instance uintptr, signal string, cb, data, notify, flags uintptr) uint64
	webViewGetType     func() uintptr
	webViewGetSettings func(uintptr) uintptr
	settingsGetWebRTC  func(uintptr) bool
	settingsSetWebRTC  func(uintptr, bool)
	navDecisionAction  func(uintptr) uintptr
	actionGetRequest   func(uintptr) uintptr
	actionIsRedirect   func(uintptr) bool
	requestGetURI      func(uintptr) string
	decisionIgnore     func(uintptr)

	mu       sync.Mutex
	rule     Rule
	ruleSet  bool
	logf     func(format string, args ...any)
	callback uintptr
)

func load() error {
	loadOnce.Do(func() {
		var webkit, gtk uintptr
		gtk4 := true
		webkit, loadErr = purego.Dlopen("libwebkitgtk-6.0.so.4", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if loadErr == nil {
			gtk, loadErr = purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		} else {
			gtk4 = false
			webkit, loadErr = purego.Dlopen("libwebkit2gtk-4.1.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if loadErr == nil {
				gtk, loadErr = purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			}
		}
		if loadErr != nil {
			return
		}
		gobject, err := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			loadErr = err
			return
		}
		if gtk4 {
			purego.RegisterLibFunc(&gtkWindowGetChild, gtk, "gtk_window_get_child")
			purego.RegisterLibFunc(&gtkOverlayGetChild, gtk, "gtk_overlay_get_child")
		} else {
			purego.RegisterLibFunc(&gtkBinGetChild, gtk, "gtk_bin_get_child")
		}
		purego.RegisterLibFunc(&gTypeIsA, gobject, "g_type_check_instance_is_a")
		purego.RegisterLibFunc(&gSignalConnectData, gobject, "g_signal_connect_data")
		purego.RegisterLibFunc(&webViewGetType, webkit, "webkit_web_view_get_type")
		purego.RegisterLibFunc(&webViewGetSettings, webkit, "webkit_web_view_get_settings")
		purego.RegisterLibFunc(&settingsGetWebRTC, webkit, "webkit_settings_get_enable_webrtc")
		purego.RegisterLibFunc(&settingsSetWebRTC, webkit, "webkit_settings_set_enable_webrtc")
		purego.RegisterLibFunc(&navDecisionAction, webkit, "webkit_navigation_policy_decision_get_navigation_action")
		purego.RegisterLibFunc(&actionGetRequest, webkit, "webkit_navigation_action_get_request")
		purego.RegisterLibFunc(&actionIsRedirect, webkit, "webkit_navigation_action_is_redirect")
		purego.RegisterLibFunc(&requestGetURI, webkit, "webkit_uri_request_get_uri")
		purego.RegisterLibFunc(&decisionIgnore, webkit, "webkit_policy_decision_ignore")
	})
	return loadErr
}

// findWebView desce da janela até a WebKitWebView (pode estar sob um
// GtkOverlay de carregamento).
func findWebView(win uintptr) uintptr {
	wt := webViewGetType()
	child := func(w uintptr) uintptr {
		if gtkWindowGetChild != nil {
			return gtkWindowGetChild(w)
		}
		return gtkBinGetChild(w)
	}
	c := child(win)
	for range 4 {
		if c == 0 {
			return 0
		}
		if gTypeIsA(c, wt) {
			return c
		}
		if gtkOverlayGetChild != nil {
			c = gtkOverlayGetChild(c)
		} else {
			c = gtkBinGetChild(c)
		}
	}
	return 0
}

// Install liga a guarda na webview da janela window (o Window() do Glaze),
// desliga o WebRTC e devolve erro se não achar a webview. Rodar na thread
// da interface, depois de Navigate (antes a webview não está na janela) e
// antes de Run (a navegação só começa no laço da interface). log pode ser
// nil.
func Install(window unsafe.Pointer, r Rule, log func(string, ...any)) error {
	if err := load(); err != nil {
		return err
	}
	wv := findWebView(uintptr(window))
	if wv == 0 {
		return errors.New("navguard: webview não encontrada")
	}
	if s := webViewGetSettings(wv); s != 0 && settingsGetWebRTC(s) {
		settingsSetWebRTC(s, false)
	}
	mu.Lock()
	rule, ruleSet, logf = r, true, log
	if callback == 0 {
		callback = purego.NewCallback(decide)
	}
	cb := callback
	mu.Unlock()
	gSignalConnectData(wv, "decide-policy", cb, 0, 0, 0)
	return nil
}

// decide é o "decide-policy": TRUE = tratado (recusado); FALSE = segue o
// padrão do WebKit.
func decide(webview, decision, kind, data uintptr) uintptr {
	if kind != decisionNavigation && kind != decisionNewWindow {
		return 0
	}
	act := navDecisionAction(decision)
	if act == 0 {
		return 0
	}
	uri := requestGetURI(actionGetRequest(act))
	mu.Lock()
	r, set, l := rule, ruleSet, logf
	mu.Unlock()
	ok := set && Allowed(r, uri)
	if l != nil && !ok {
		l("navguard: recusada (redirect=%v): %s", actionIsRedirect(act), uri)
	}
	if ok {
		return 0
	}
	decisionIgnore(decision)
	return 1
}
