package ui

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

func TestHosts(t *testing.T) {
	ran := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ran = true
		if !hostsChecked(r.Context()) {
			t.Error("the request passed without the mark of Hosts")
		}
	})
	for _, c := range []struct {
		what, entry, host string
		edit              func(r *http.Request)
		pass              bool
	}{
		{"listed host", "192.168.1.5:8081", "192.168.1.5:8081", nil, true},
		{"rebound name", "192.168.1.5:8081", "evil.example:8081", func(r *http.Request) { r.Header.Set("Origin", "http://evil.example:8081") }, false},
		{"same address without the port", "192.168.1.5:8081", "192.168.1.5", nil, false},
		{"case of a name", "lan.example:8081", "LAN.Example:8081", nil, true},
		{"trailing dot", "lan.example:8081", "lan.example.:8081", nil, false},
		{"default port", "lan.example", "lan.example", nil, true},
		{"default port written in the entry", "lan.example:80", "lan.example", nil, false},
		{"default port written by the browser", "lan.example:80", "lan.example:80", nil, true},
		{"default port written", "lan.example", "lan.example:80", nil, false},
		{"IPv6 address", "[fe80::1]:8081", "[FE80::1]:8081", nil, true},
		{"no Host", "lan.example", "", nil, false},
		{"forwarded host", "lan.example", "evil.example", func(r *http.Request) { r.Header.Set("X-Forwarded-Host", "lan.example") }, false},
	} {
		ran = false
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Host = c.host
		if c.edit != nil {
			c.edit(r)
		}
		rw := httptest.NewRecorder()
		Hosts(next, c.entry).ServeHTTP(rw, r)
		switch {
		case ran != c.pass:
			t.Errorf("%s: passed %v, want %v", c.what, ran, c.pass)
		case !c.pass && (rw.Code != http.StatusForbidden || rw.Header().Get("Set-Cookie") != ""):
			t.Errorf("%s: %d %v, want 403 without a cookie", c.what, rw.Code, rw.Header())
		}
	}
}

func TestHostsEntriesChecked(t *testing.T) {
	next := http.NotFoundHandler()
	for entry, want := range map[string]string{
		"http://192.168.1.5:8081": "scheme",
		"0x7f.1":                  "IPv4",
		"[fe80::1%eth0]:8081":     "zone",
		"café.example":            "punycode",
		"[fe80:0:0::1]:8081":      "[fe80::1]:8081",
		"":                        "empty",
		"lan.example.":            "trailing dot",
		"*.example":               "wildcard",
		"user@lan.example":        "user",
		"lan.example/path":        "path",
		"lan.example?q":           "query",
		"lan.example:0":           "port",
		"lan.example:080":         "port",
		"fe80::1":                 "host",
		"192.168.001.5":           "canonical",
		"[192.168.1.5]":           "IPv6",
	} {
		func() {
			defer func() {
				v, _ := recover().(string)
				if !strings.Contains(v, `"`+entry+`"`) || !strings.Contains(v, want) {
					t.Errorf("Hosts(h, %q): panic %q, want one naming the entry and %q", entry, v, want)
				}
			}()
			Hosts(next, entry)
		}()
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("Hosts(h): no panic")
			}
		}()
		Hosts(next)
	}()
	for _, entry := range []string{"lan.example", "lan.example:8081", "xn--caf-dma.example", "192.168.1.5", "[fe80::1]", "[::1]:8081", "my_host"} {
		Hosts(next, entry)
	}
}

func TestPlainUnguarded(t *testing.T) {
	request := func(remote string, edit func(r *http.Request) *http.Request) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = remote
		if edit != nil {
			r = edit(r)
		}
		return r
	}
	host := func(h string) func(r *http.Request) *http.Request {
		return func(r *http.Request) *http.Request { r.Host = h; return r }
	}
	wrapped := func(r *http.Request) *http.Request {
		var out *http.Request
		Hosts(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { out = r }), "example.com").ServeHTTP(httptest.NewRecorder(), r)
		return out
	}
	for _, c := range []struct {
		what string
		r    *http.Request
		want bool
	}{
		{"LAN request", request("192.168.1.20:5000", nil), true},
		{"IPv6 LAN request", request("[fe80::2]:5000", nil), true},
		{"proxy on loopback, Host localhost", request("127.0.0.1:5000", host("localhost:8080")), false},
		{"proxy on IPv6 loopback, Host [::1]", request("[::1]:5000", host("[::1]:8080")), false},
		{"loopback, Host 127.0.0.1", request("127.0.0.1:5000", host("127.0.0.1:8080")), false},
		{"loopback, Host below .localhost", request("127.0.0.1:5000", host("app.localhost:8080")), false},
		{"loopback, a name resolving to it (rebinding)", request("127.0.0.1:5000", host("evil.example:8080")), true},
		{"loopback proxy passing the public name", request("127.0.0.1:5000", host("example.com")), true},
		{"wrapped loopback listener", request("127.0.0.1:5000", wrapped), false},
		{"wrapped handler", request("192.168.1.20:5000", wrapped), false},
		{"TLS", request("192.168.1.20:5000", func(r *http.Request) *http.Request { r.TLS = &tls.ConnectionState{}; return r }), false},
		{"no address", request("@", nil), false},
	} {
		if got := plainUnguarded(c.r); got != c.want {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
	}
	t.Cleanup(render.SwitchDev(true))
	if plainUnguarded(request("192.168.1.20:5000", nil)) {
		t.Error("development mode: warned")
	}
}
