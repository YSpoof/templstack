package treetest_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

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
	unknown := send(lanH, http.MethodGet, dir+"code-000000000000000000000000.js", "", "", admin)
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
		if own := integrity(lanH, file); !regexp.MustCompile(`"/_templstack/runtime-[0-9a-f]{24}/` + file + `":"` + regexp.QuoteMeta(own) + `"`).MatchString(body) {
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
