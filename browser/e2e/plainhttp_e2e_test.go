//go:build e2e

package e2e_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// plainHTTPServer serves /start, which sets the cookie theme, starts a
// session, sets a flash and redirects to /check, which shows what its
// request carried, behind wrap for the host lan.test:port.
func plainHTTPServer(wrap func(http.Handler, ...string) http.Handler, host string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/start", ui.Page(func(r *http.Request) templ.Component {
		ctx := r.Context()
		ui.SetCookie(ctx, "theme", "dark", time.Hour)
		ui.StartSession(ctx, time.Hour)
		ui.Flash(ctx, "success", "Saved")
		return ui.Redirect("/check")
	}))
	mux.Handle("/check", ui.Page(func(r *http.Request) templ.Component {
		ctx := r.Context()
		kind, text := ui.Flashed(ctx)
		seen := fmt.Sprintf("theme=%s session=%t flash=%s:%s", ui.Cookie(ctx, "theme"), ui.Session(ctx) != "", kind, text)
		return templ.Raw(`<!DOCTYPE html><html><head><title>Check</title></head><body><p id="seen">` + seen + `</p></body></html>`)
	}))
	return wrap(mux, host)
}

// TestPlainHTTPInTheBrowser opens a plain HTTP page under a host name other
// than localhost, which a browser does not take for a secure origin, outside
// development mode: through ui.PlainHTTP the cookie, the session and the
// flash set before a redirect reach the destination; through ui.Hosts the
// browser drops their Secure __Host- cookies and none does.
func TestPlainHTTPInTheBrowser(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	for _, c := range []struct {
		what string
		wrap func(http.Handler, ...string) http.Handler
		want string
	}{
		{"ui.PlainHTTP", ui.PlainHTTP, "theme=dark session=true flash=success:Saved"},
		{"ui.Hosts", ui.Hosts, "theme= session=false flash=:"},
	} {
		srv := httptest.NewUnstartedServer(nil)
		_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
		host := "lan.test:" + port
		srv.Config.Handler = plainHTTPServer(c.wrap, host)
		srv.Start()
		dom := dumpDOM(t, "http://"+host+"/start", "MAP lan.test 127.0.0.1")
		srv.Close()
		if !strings.Contains(dom, `<p id="seen">`+c.want+`</p>`) {
			t.Errorf("%s: the destination shows\n%s\nwant %q", c.what, dom, c.want)
		}
	}
}

// dumpDOM loads url in headless Chrome, with the host resolver rules rules,
// and returns the document after its load, redirects followed.
func dumpDOM(t *testing.T, url, rules string) string {
	t.Helper()
	profile, err := os.MkdirTemp("../testdata", "tmp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, chrome(t),
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--user-data-dir="+profile,
		"--host-resolver-rules="+rules, "--disable-features=HttpsUpgrades",
		"--dump-dom", url).Output()
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	return string(out)
}
