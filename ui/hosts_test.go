package ui

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// TestHosts checks ui.Hosts and ui.PlainHTTP, which share the allowlist, and
// their Func forms with a rule that lists the same hosts.
func TestHosts(t *testing.T) {
	ran, plain := false, false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ran = true
		if !hostsChecked(r.Context()) || plainDeclared(r.Context()) != plain {
			t.Errorf("the request passed with the marks %v %v, want true %v", hostsChecked(r.Context()), plainDeclared(r.Context()), plain)
		}
	})
	wrappers := []struct {
		plain bool
		wrap  wrapper
	}{{false, Hosts}, {true, PlainHTTP}, {false, listed(HostsFunc)}, {true, listed(PlainHTTPFunc)}}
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
		for i, w := range wrappers {
			ran, plain = false, w.plain
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Host = c.host
			if c.edit != nil {
				c.edit(r)
			}
			rw := httptest.NewRecorder()
			w.wrap(next, c.entry).ServeHTTP(rw, r)
			switch {
			case ran != c.pass:
				t.Errorf("%s, wrapper %d: passed %v, want %v", c.what, i, ran, c.pass)
			case !c.pass && (rw.Code != http.StatusForbidden || rw.Header().Get("Set-Cookie") != ""):
				t.Errorf("%s, wrapper %d: %d %v, want 403 without a cookie", c.what, i, rw.Code, rw.Header())
			}
		}
	}
}

func TestHostsEntriesChecked(t *testing.T) {
	for name, wrap := range map[string]wrapper{"ui.Hosts": Hosts, "ui.PlainHTTP": PlainHTTP} {
		checkEntries(t, name, wrap)
	}
}

// checkEntries checks the entries wrap, named name, takes and refuses.
func checkEntries(t *testing.T, name string, wrap wrapper) {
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
				if !strings.HasPrefix(v, name+": ") || !strings.Contains(v, `"`+entry+`"`) || !strings.Contains(v, want) {
					t.Errorf("%s(h, %q): panic %q, want one naming %s, the entry and %q", name, entry, v, name, want)
				}
			}()
			wrap(next, entry)
		}()
	}
	func() {
		defer func() {
			if v, _ := recover().(string); !strings.HasPrefix(v, name+": no host given") || !strings.Contains(v, name+"(h, ") {
				t.Errorf("%s(h): panic %q", name, v)
			}
		}()
		wrap(next)
	}()
	for _, entry := range []string{"lan.example", "lan.example:8081", "xn--caf-dma.example", "192.168.1.5", "[fe80::1]", "[::1]:8081", "my_host"} {
		wrap(next, entry)
	}
}

// TestHostsFunc checks what is the Func forms' own: what allow gets, no call
// without Host, an answer that changes, a nil allow.
func TestHostsFunc(t *testing.T) {
	for name, wrap := range map[string]func(http.Handler, func(string) bool) http.Handler{"ui.HostsFunc": HostsFunc, "ui.PlainHTTPFunc": PlainHTTPFunc} {
		var asked []string
		answer, ran := true, false
		h := wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { ran = true }), func(host string) bool {
			asked = append(asked, host)
			return answer
		})
		for _, c := range []struct {
			what, host string
			answer     bool
			asked      []string
		}{
			{"allowed", "LAN.Example:8081", true, []string{"lan.example:8081"}},
			{"refused", "evil.example:8081", false, []string{"evil.example:8081"}},
			{"allowed again", "lan.example:8081", true, []string{"lan.example:8081"}},
			{"no Host", "", true, nil},
		} {
			asked, answer, ran = nil, c.answer, false
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Host = c.host
			h.ServeHTTP(httptest.NewRecorder(), r)
			switch pass := c.answer && c.host != ""; {
			case !slices.Equal(asked, c.asked):
				t.Errorf("%s, %s: allow got %q, want %q", name, c.what, asked, c.asked)
			case ran != pass:
				t.Errorf("%s, %s: passed %v, want %v", name, c.what, ran, pass)
			}
		}
		func() {
			defer func() {
				if v, _ := recover().(string); !strings.HasPrefix(v, name+": allow is nil") {
					t.Errorf("%s(h, nil): panic %q", name, v)
				}
			}()
			wrap(http.NotFoundHandler(), nil)
		}()
	}
}

// TestHostsFuncAddressRule documents the rule of docs/listeners.md that
// admits any address: allow gets the whole Host header, so parsing it
// refuses a name that only starts like an address.
func TestHostsFuncAddressRule(t *testing.T) {
	h := HostsFunc(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), func(host string) bool {
		_, err := netip.ParseAddrPort(host)
		return err == nil
	})
	for host, want := range map[string]int{
		"192.168.1.5:8081":                 http.StatusOK,
		"[fe80::1]:8081":                   http.StatusOK,
		"192.168.1.5.evil.example:8081":    http.StatusForbidden,
		"192.168.1.5":                      http.StatusForbidden,
		"evil.example:8081":                http.StatusForbidden,
		"192.168.1.5:8081.evil.example:80": http.StatusForbidden,
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Host = host
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		if rw.Code != want {
			t.Errorf("Host %q: %d, want %d", host, rw.Code, want)
		}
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
	through := func(wrap wrapper) func(r *http.Request) *http.Request {
		return func(r *http.Request) *http.Request {
			var out *http.Request
			wrap(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { out = r }), "example.com").ServeHTTP(httptest.NewRecorder(), r)
			return out
		}
	}
	wrapped := through(Hosts)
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
		{"handler declared plain HTTP", request("192.168.1.20:5000", through(PlainHTTP)), false},
		{"handler behind a rule", request("192.168.1.20:5000", through(listed(HostsFunc))), false},
		{"handler declared plain HTTP by a rule", request("192.168.1.20:5000", through(listed(PlainHTTPFunc))), false},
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
