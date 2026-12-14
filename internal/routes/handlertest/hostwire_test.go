package handlertest_test

import (
	"bufio"
	"bytes"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/realui"
	"github.com/yspoof/templstack/ui"
)

// The host checks as net/http hands them the request, from bytes on a
// connection: ui.Hosts around a generated handler, and the generated
// handler in development mode. A refusal runs nothing behind it: no cookie
// is set or deleted and nothing is logged.

// wireCase is one request: its target, protocol and Host header lines, and
// whether ui.Hosts and the development check serve it. bad marks a request
// net/http answers 400 itself, before any handler.
type wireCase struct {
	what, target, proto string
	hosts               []string
	listed, local, bad  bool
}

var wireCases = []wireCase{
	{what: "listed name", hosts: []string{"lan.example"}, listed: true},
	{what: "case and port", hosts: []string{"LAN.Example:8081"}, listed: true},
	{what: "trailing dot", hosts: []string{"lan.example."}},
	{what: "default port written", hosts: []string{"lan.example:80"}},
	{what: "another port", hosts: []string{"lan.example:9"}},
	{what: "rebound name", hosts: []string{"evil.example:8081"}},
	{what: "name that starts as a listed one", hosts: []string{"lan.example.evil.example"}},
	{what: "two ports", hosts: []string{"lan.example:8081:8081"}},
	{what: "two names in one field", hosts: []string{"lan.example,evil.example"}},
	{what: "listed address", hosts: []string{"192.168.1.5:8081"}, listed: true, local: true},
	{what: "address without its port", hosts: []string{"192.168.1.5"}, local: true},
	{what: "IPv6, upper case", hosts: []string{"[FE80::1]:8081"}, listed: true, local: true},
	{what: "IPv6 written long", hosts: []string{"[fe80:0:0:0:0:0:0:1]:8081"}, local: true},
	{what: "IPv6 with a zone", hosts: []string{"[fe80::1%25eth0]:8081"}, local: true},
	{what: "IPv6 without brackets", hosts: []string{"fe80::1"}, local: true},
	{what: "localhost", hosts: []string{"localhost:8081"}, local: true},
	{what: "below .localhost", hosts: []string{"App.Localhost"}, local: true},
	{what: "localhost with a trailing dot", hosts: []string{"localhost."}},
	{what: "localhost as a label of another name", hosts: []string{"localhost.evil.example"}},
	{what: "a port that ends in .localhost", hosts: []string{"evil.example:.localhost"}},
	// Names a browser reads as an IPv4 address and sends as 127.0.0.1: as
	// written they are names, and no one's.
	{what: "decimal IPv4", hosts: []string{"2130706433:8081"}},
	{what: "hexadecimal IPv4", hosts: []string{"0x7f.1:8081"}},
	{what: "short IPv4", hosts: []string{"127.1"}},
	{what: "octal IPv4", hosts: []string{"0177.0.0.1"}},
	{what: "no Host, HTTP/1.0", proto: "HTTP/1.0"},
	{what: "no Host, HTTP/1.1", bad: true},
	{what: "Host twice", hosts: []string{"lan.example", "evil.example"}, bad: true},
	{what: "Host twice, the same", hosts: []string{"lan.example", "lan.example"}, bad: true},
	{what: "user information", hosts: []string{"lan.example@evil.example"}, bad: true},
	{what: "a path in Host", hosts: []string{"lan.example/evil.example"}, bad: true},
	{what: "a space in Host", hosts: []string{"lan.example evil.example"}, bad: true},
	// An absolute target, as a browser sends to a forward proxy, names the
	// host the browser asked for: net/http takes it and ignores Host.
	{what: "absolute target of a listed name", target: "http://lan.example/", hosts: []string{"evil.example"}, listed: true},
	{what: "absolute target of another name", target: "http://evil.example/", hosts: []string{"lan.example"}},
	{what: "absolute target of localhost", target: "http://localhost:8081/", hosts: []string{"evil.example"}, local: true},
	{what: "absolute target of another name, Host localhost", target: "http://evil.example/", hosts: []string{"localhost"}},
}

// ask sends c over a new connection to addr, with the framework's cookies,
// and returns the answer.
func ask(t *testing.T, addr string, c wireCase) *http.Response {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	target, proto := c.target, c.proto
	if target == "" {
		target = "/"
	}
	if proto == "" {
		proto = "HTTP/1.1"
	}
	var b strings.Builder
	b.WriteString("GET " + target + " " + proto + "\r\n")
	for _, h := range c.hosts {
		b.WriteString("Host: " + h + "\r\n")
	}
	b.WriteString("Cookie: session=x; flash=info%3Ahello; __Host-session=x; __Host-flash=info%3Ahello\r\nX-Forwarded-Host: lan.example\r\nConnection: close\r\n\r\n")
	if _, err := io.WriteString(conn, b.String()); err != nil {
		t.Fatal(err)
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("%s: %v", c.what, err)
	}
	return res
}

// refusedCleanly reports a 403 holding text that carries no cookie and no
// header of the framework's.
func refusedCleanly(res *http.Response, text string) bool {
	body, _ := io.ReadAll(res.Body)
	for name := range res.Header {
		if name == "Set-Cookie" || strings.HasPrefix(name, "X-Templstack-") {
			return false
		}
	}
	return res.StatusCode == http.StatusForbidden && strings.Contains(string(body), text)
}

// captureLog returns the log written from now on.
func captureLog(t *testing.T) *bytes.Buffer {
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &log
}

func TestHostsOnTheWire(t *testing.T) {
	log := captureLog(t)
	var ran atomic.Int32
	inner := realui.Handler()
	counted := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ran.Add(1)
		inner.ServeHTTP(w, r)
	})
	srv := httptest.NewServer(ui.Hosts(counted, "lan.example", "lan.example:8081", "192.168.1.5:8081", "[fe80::1]:8081"))
	defer srv.Close()
	for _, c := range wireCases {
		before, logged := ran.Load(), log.Len()
		res := ask(t, srv.Listener.Addr().String(), c)
		passed := ran.Load() != before
		switch {
		case c.bad:
			if res.StatusCode != http.StatusBadRequest || passed {
				t.Errorf("%s: %d, the handler ran %v; want net/http's 400", c.what, res.StatusCode, passed)
			}
		case passed != c.listed:
			t.Errorf("%s: the handler ran %v, want %v (%d)", c.what, passed, c.listed, res.StatusCode)
		case !c.listed && (!refusedCleanly(res, "unknown host") || log.Len() != logged):
			t.Errorf("%s: %d %v, logged %q; want a bare 403", c.what, res.StatusCode, res.Header, log.String()[logged:])
		}
	}
}

func TestDevHostOnTheWire(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	log := captureLog(t)
	srv := httptest.NewServer(realui.Handler())
	defer srv.Close()
	for _, c := range wireCases {
		logged := log.Len()
		res := ask(t, srv.Listener.Addr().String(), c)
		switch {
		case c.bad:
			if res.StatusCode != http.StatusBadRequest {
				t.Errorf("%s: %d, want net/http's 400", c.what, res.StatusCode)
			}
		case c.local:
			if res.StatusCode != http.StatusOK {
				t.Errorf("%s: %d, want the page", c.what, res.StatusCode)
			}
		case !refusedCleanly(res, "TEMPLSTACK_DEV_HOSTS") || log.Len() != logged:
			t.Errorf("%s: %d %v, logged %q; want a bare 403", c.what, res.StatusCode, res.Header, log.String()[logged:])
		}
	}
}

// HTTP/2 names the host in :authority, which net/http gives as r.Host.
func TestHostChecksOverHTTP2(t *testing.T) {
	var ran atomic.Int32
	inner := realui.Handler()
	srv := httptest.NewUnstartedServer(ui.Hosts(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ran.Add(1)
		inner.ServeHTTP(w, r)
	}), "lan.example"))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	for host, listed := range map[string]bool{"lan.example": true, "LAN.example": true, "evil.example": false, "lan.example.": false, "lan.example:443": false} {
		r, err := http.NewRequest(http.MethodGet, srv.URL+"/", nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Host = host
		before := ran.Load()
		res, err := srv.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		if passed := ran.Load() != before; res.ProtoMajor != 2 || passed != listed || !listed && !refusedCleanly(res, "unknown host") {
			t.Errorf(":authority %s over HTTP/%d: the handler ran %v, want %v (%d)", host, res.ProtoMajor, passed, listed, res.StatusCode)
		}
		_ = res.Body.Close()
	}
}
