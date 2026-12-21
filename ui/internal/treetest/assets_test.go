package treetest_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/treetest/lan"
	"github.com/yspoof/templstack/ui/internal/treetest/web"
)

func TestExpressionCodeOfATree(t *testing.T) {
	for _, c := range []struct {
		name      string
		h         http.Handler
		has, lack []string
	}{
		{"lan", lanH, []string{"1a1a", "c0c0"}, []string{"adad", "d0d0", "5a5a"}},
		// adad, of web/admin behind RequireAdmin, is in that directory's
		// code module (TestCodeModuleOfATree).
		{"web", webH, []string{"c0c0", "d0d0", "5a5a"}, []string{"1a1a", "adad"}},
	} {
		body := get(c.h, "/_templstack/exprs.js").Body.String()
		for _, key := range c.has {
			if !strings.Contains(body, `"`+key+`"`) {
				t.Errorf("exprs.js of %s lacks %s: %s", c.name, key, body)
			}
		}
		for _, key := range c.lack {
			if strings.Contains(body, `"`+key+`"`) {
				t.Errorf("exprs.js of %s holds %s: %s", c.name, key, body)
			}
		}
	}
}

// The code module of web/admin is web's only: lan answers its name as an
// unknown one.
func TestCodeModuleOfATree(t *testing.T) {
	sum := sha256.Sum256([]byte(web.Path + "/admin"))
	dir := runtimeDirOf(t, webH)
	module := dir + "code-" + hex.EncodeToString(sum[:12]) + ".js"
	admin := func(r *http.Request) { r.Header.Set("X-User", "admin") }
	if rw := send(webH, http.MethodGet, module, "", "", admin); rw.Code != 200 || !strings.Contains(rw.Body.String(), `"adad"`) {
		t.Errorf("web: %d %q", rw.Code, rw.Body)
	}
	if rw := get(webH, module); rw.Code != http.StatusForbidden || strings.Contains(rw.Body.String(), `"adad"`) {
		t.Errorf("web, not an admin: %d %q", rw.Code, rw.Body)
	}
	// Not 24 zeros: that name is the runtime's probe, which alone names the build.
	unknown := send(lanH, http.MethodGet, dir+"code-0123456789abcdef01234567.js", "", "", admin)
	sameAnswer(t, "lan: web's code module", send(lanH, http.MethodGet, module, "", "", admin), unknown)
	if unknown.Code != http.StatusNotFound {
		t.Errorf("lan: unknown module %d", unknown.Code)
	}
}

func TestPageListOfATree(t *testing.T) {
	if got := get(lanH, "/_templstack/pages.js").Body.String(); got != "export default [\"/p/{}\",\"/t/{}\"];\n" {
		t.Errorf("pages.js of lan: %q", got)
	}
	if got := get(webH, "/_templstack/pages.js").Body.String(); got != "export default [\"/admin\",\"/admin/t/{}\",\"/late\",\"/t/{}\"];\n" {
		t.Errorf("pages.js of web: %q", got)
	}
	// A link to another tree's page gets that handler's 404.
	if rw := get(lanH, "/admin"); rw.Code != 404 {
		t.Errorf("lan: /admin: %d, want 404", rw.Code)
	}
	if rw := get(webH, "/p/abc"); rw.Code != 404 {
		t.Errorf("web: /p/abc: %d, want 404", rw.Code)
	}
	if rw := get(lanH, "/p/abc"); rw.Code != 200 {
		t.Errorf("lan: /p/abc: %d, want 200", rw.Code)
	}
}

func TestOneBuildValueForEveryHandler(t *testing.T) {
	web.Views["plain"] = func() templ.Component { return templ.Raw("plain") }
	fromWeb, fromLan := get(webH, "/t/plain").Header().Get("X-Templstack-Page"), get(lanH, "/p/abc").Header().Get("X-Templstack-Page")
	if fromWeb == "" || fromWeb != fromLan {
		t.Fatalf("builds %q and %q, want one", fromWeb, fromLan)
	}
	rw := call(lanH, "lan.open", func(r *http.Request) {
		runtimeRequest(r)
		r.Header.Set("X-Templstack-Page", fromLan)
	})
	if rw.Code != 200 {
		t.Errorf("call from a page of lan: %d, want 200", rw.Code)
	}
}

func TestTreeServiceWorker(t *testing.T) {
	module := get(lan.ServiceWorker(lanH, ui.Worker{}), "/_templstack/serviceWorkerBuild.js")
	if module.Code != 200 {
		t.Fatalf("build module of lan: %d", module.Code)
	}
	integrity := func(h http.Handler, file string) string {
		sum := sha256.Sum256(get(h, "/_templstack/"+file).Body.Bytes())
		return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
	}
	body := module.Body.String()
	for _, file := range []string{"exprs.js", "pages.js"} {
		if own := integrity(lanH, file); !regexp.MustCompile(`"/_templstack/runtime-[0-9a-f]{24}/` + regexp.QuoteMeta(contentNameOf(lanH, file)) + `":"` + regexp.QuoteMeta(own) + `"`).MatchString(body) {
			t.Errorf("build module of lan: %s is not %s: %s", file, own, body)
		}
		if other := integrity(webH, file); strings.Contains(body, other) {
			t.Errorf("build module of lan holds the hash of web's %s", file)
		}
	}
	requireLogin := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-User") == "" {
				http.Redirect(w, r, "/signin", http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	if rw := get(web.ServiceWorker(requireLogin(webH), ui.Worker{}), "/_templstack/serviceWorkerBuild.js"); rw.Code != 200 {
		t.Errorf("build module behind a sign-in: %d, want 200", rw.Code)
	}
	defer func() {
		if v, _ := recover().(string); !strings.Contains(v, "web.ServiceWorker") || !strings.Contains(v, "lan.ServiceWorker") {
			t.Errorf("ui.ServiceWorker in a tree program: panic %q, want one naming the trees' wrappers", v)
		}
	}()
	ui.ServiceWorker(webH, ui.Worker{})
}

// TestTreeServiceWorkerNetwork: a tree's generated ServiceWorker passes
// Worker.Network through to its build module, in production and in
// development mode, and refuses a bad entry at start-up, naming it.
func TestTreeServiceWorkerNetwork(t *testing.T) {
	h := lan.ServiceWorker(lanH, ui.Worker{Network: []string{"/cleanup"}})
	for _, dev := range []bool{false, true} {
		restore := render.SwitchDev(dev)
		r := httptest.NewRequest(http.MethodGet, "/_templstack/serviceWorkerBuild.js", nil)
		r.Host = "127.0.0.1" // a local host: development mode refuses another
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		restore()
		if body := rw.Body.String(); rw.Code != 200 || !strings.Contains(body, "\nexport const network = [\"/cleanup\"];\n") {
			t.Errorf("dev=%v: build module of lan: %d %s", dev, rw.Code, body)
		}
	}
	defer func() {
		if v, _ := recover().(string); !strings.Contains(v, `lan.ServiceWorker: Network: "/cleanup/": not a clean path`) {
			t.Errorf("bad entry: panic %q, want one naming it", v)
		}
	}()
	lan.ServiceWorker(lanH, ui.Worker{Network: []string{"/cleanup/"}})
}

// TestTreeServiceWorkerNetworkPreload: a tree's worker answers the
// navigation preload of a page of Network 204 before the tree's handler,
// in production and in development mode; the browser's own request and the
// preload of another page reach it.
func TestTreeServiceWorkerNetworkPreload(t *testing.T) {
	calls := 0
	counted := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		lanH.ServeHTTP(w, r)
	})
	h := lan.ServiceWorker(counted, ui.Worker{Network: []string{"/t/plain"}})
	send := func(target string, preload bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, target, nil)
		r.Host = "127.0.0.1" // a local host: development mode refuses another
		if preload {
			r.Header.Set("Service-Worker-Navigation-Preload", "true")
		}
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		return rw
	}
	for _, dev := range []bool{false, true} {
		restore := render.SwitchDev(dev)
		for _, target := range []string{"/t/plain", "/t/plain/", "/t/plain?token=1"} {
			calls = 0
			if rw := send(target, true); rw.Code != http.StatusNoContent || calls != 0 {
				t.Errorf("dev=%v: preload of %s: %d, next ran %d times", dev, target, rw.Code, calls)
			}
		}
		for _, c := range []struct {
			target  string
			preload bool
		}{{"/t/plain", false}, {"/t/scripts", true}} {
			calls = 0
			if send(c.target, c.preload); calls != 1 {
				t.Errorf("dev=%v: %s preload=%v: next ran %d times, want 1", dev, c.target, c.preload, calls)
			}
		}
		restore()
	}
}

// runtimeDirOf returns the runtime directory the script element of a page
// of h names: /t/scripts, which renders ui.Scripts() in web and lan.
func runtimeDirOf(t *testing.T, h http.Handler) string {
	t.Helper()
	scripts := func() templ.Component { return ui.Scripts() }
	web.Views["scripts"], lan.Views["scripts"] = scripts, scripts
	page := get(h, "/t/scripts").Body.String()
	m := regexp.MustCompile(`<script type="module" src="(/_templstack/runtime-[0-9a-f]{24}/)runtime\.js"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no runtime script element in %q", page)
	}
	return m[1]
}

// Scenarios of "Tree files in the runtime directory" (the hand-mounted
// ui.Assets() is in TestEntriesOutsideHandler).
func TestTreeFilesInRuntimeDirectory(t *testing.T) {
	dir := runtimeDirOf(t, webH)
	if other := runtimeDirOf(t, lanH); other != dir {
		t.Errorf("web's pages load %s, lan's %s; want one directory", dir, other)
	}
	for _, c := range []struct {
		name string
		h    http.Handler
	}{{"lan", lanH}, {"web", webH}} {
		for _, file := range []string{"exprs.js", "pages.js"} {
			plain, inDir := get(c.h, "/_templstack/"+file), get(c.h, dir+file)
			if inDir.Code != 200 || inDir.Body.String() != plain.Body.String() || inDir.Header().Get("Cache-Control") != "no-cache" {
				t.Errorf("%s: %s%s: %d %q, Cache-Control %q; want the plain path's %q", c.name, dir, file, inDir.Code, inDir.Body, inDir.Header().Get("Cache-Control"), plain.Body)
			}
		}
	}
	if body := get(lanH, dir+"exprs.js").Body.String(); !strings.Contains(body, `"1a1a"`) || strings.Contains(body, `"adad"`) {
		t.Errorf("lan's exprs.js in the directory: %s", body)
	}
	h := ui.Hosts(lanH, "192.168.1.5:8081")
	for host, want := range map[string]int{"evil.example:8081": 403, "192.168.1.5:8081": 200} {
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "http://"+host+dir+"runtime.js", nil))
		if rw.Code != want {
			t.Errorf("ui.Hosts, Host %s: %s: %d, want %d", host, dir+"runtime.js", rw.Code, want)
		}
	}
}

// contentNameOf returns the content name of file, exprs.js or pages.js, as
// h serves it at its plain path: stem-, 24 hexadecimal digits of its
// SHA-256, .js.
func contentNameOf(h http.Handler, file string) string {
	sum := sha256.Sum256(get(h, "/_templstack/"+file).Body.Bytes())
	return strings.TrimSuffix(file, ".js") + "-" + hex.EncodeToString(sum[:12]) + ".js"
}

// Each tree's handler answers the content names of its own files only (a
// hand-mounted ui.Assets() in TestEntriesOutsideHandler).
func TestTreeContentNames(t *testing.T) {
	dir := runtimeDirOf(t, webH)
	for _, file := range []string{"exprs.js", "pages.js"} {
		web, lan := contentNameOf(webH, file), contentNameOf(lanH, file)
		if web == lan {
			t.Fatalf("%s: web and lan both name it %s", file, web)
		}
		for _, c := range []struct {
			name       string
			h          http.Handler
			own, other string
		}{{"web", webH, web, lan}, {"lan", lanH, lan, web}} {
			rw := get(c.h, dir+c.own)
			if rw.Code != 200 || rw.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" || rw.Body.String() != get(c.h, "/_templstack/"+file).Body.String() {
				t.Errorf("%s: its own %s: %d %v", c.name, c.own, rw.Code, rw.Header())
			}
			if rw := get(c.h, dir+c.other); rw.Code != 404 || rw.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s: the other tree's %s: %d %v", c.name, c.other, rw.Code, rw.Header())
			}
		}
	}
}

// A page of each tree names that tree's files by their content on the
// script element and preloads them, so the same document in two trees has
// two head digests: no page of one is shown in place of the other's.
func TestContentNamesInTheHead(t *testing.T) {
	document := func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			io.WriteString(w, "<!DOCTYPE html><html><head>")
			if err := ui.Scripts().Render(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, "</head><body>doc</body></html>")
			return err
		})
	}
	web.Views["document"], lan.Views["document"] = document, document
	dir := runtimeDirOf(t, webH)
	head := regexp.MustCompile(`data-templstack-head="([0-9a-f]+)"`)
	digests := map[string]bool{}
	for _, c := range []struct {
		name string
		h    http.Handler
	}{{"web", webH}, {"lan", lanH}} {
		page := get(c.h, "/t/document").Body.String()
		exprs, pages := contentNameOf(c.h, "exprs.js"), contentNameOf(c.h, "pages.js")
		if !strings.Contains(page, ` data-templstack-exprs="`+exprs+`" data-templstack-pages="`+pages+`"`) {
			t.Errorf("%s: the page does not name %s and %s: %s", c.name, exprs, pages, page)
		}
		if !strings.Contains(page, `<link rel="modulepreload" href="`+dir+exprs+`"><link rel="modulepreload" href="`+dir+pages+`">`) {
			t.Errorf("%s: no links to %s and %s: %s", c.name, exprs, pages, page)
		}
		m := head.FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("%s: no head digest: %s", c.name, page)
		}
		digests[m[1]] = true
	}
	if len(digests) != 2 {
		t.Errorf("web and lan share the head digest %v", digests)
	}
}

// Every tree proves attribution at start: a root package that the stack
// does not name, as under an obfuscator, panics.
func TestAttributionProvenForEveryTree(t *testing.T) {
	defer func() {
		if v, _ := recover().(string); !strings.Contains(v, "rewrites function names") {
			t.Errorf("panic %q, want one about rewritten function names", v)
		}
	}()
	gen.Tree(gen.TreeSpec{Name: "example.com/other", Path: "example.com/other", Package: "other"})
}
