package navguard

import "testing"

func TestAllowed(t *testing.T) {
	r := Rule{Origin: "http://127.0.0.1:9", Extra: []string{"www.youtube-nocookie.com"}}
	for _, c := range []struct {
		uri  string
		want bool
	}{
		{"http://127.0.0.1:9/p/TOK/a.html", true},
		{"http://127.0.0.1:9/", true},
		{"https://www.youtube-nocookie.com/embed/x?autoplay=1", true},
		{"about:blank", true},
		{"about:srcdoc", true},
		{"https://example.com/?d=1", false},
		{"http://www.youtube-nocookie.com/embed/x", false},
		{"https://www.youtube-nocookie.com:8443/", false},
		{"https://www.youtube-nocookie.com.evil.com/", false},
		{"https://user@www.youtube-nocookie.com/", true}, // o host é o mesmo
		{"http://127.0.0.1:99/", false},
		{"http://localhost:9/", false},
		{"data:text/html,oi", false},
		{"javascript:alert(1)", false},
		{"blob:http://127.0.0.1:9/abc", false},
		{"about:config", false},
		{"", false},
	} {
		if got := Allowed(r, c.uri); got != c.want {
			t.Errorf("Allowed(%q) = %v", c.uri, got)
		}
	}
}
