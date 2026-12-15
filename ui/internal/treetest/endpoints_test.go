package treetest_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/treetest/features/ban"
	"github.com/yspoof/templstack/ui/internal/treetest/features/ban/audit"
	"github.com/yspoof/templstack/ui/internal/treetest/features/misc"
	"github.com/yspoof/templstack/ui/internal/treetest/lan"
	"github.com/yspoof/templstack/ui/internal/treetest/web"
	"github.com/yspoof/templstack/ui/internal/treetest/web/admin"
)

const urlencoded = "application/x-www-form-urlencoded"

var _ = audit.Log // created in the package's initialization, below the attached ban

// The names of another tree and of no tree get, byte for byte, the answer
// of a name that does not exist, and their functions do not run.
func TestOtherTreesNamesAnswerAsUnknown(t *testing.T) {
	runs := admin.Runs.Load() + misc.Runs.Load()
	lan.Views["about"] = func() templ.Component { return templ.Raw("about") }
	unknownCall, unknownStream, unknownShard := call(lanH, "nothing.here", nil), stream(lanH, "nothing.here", nil), shard(lanH, "nothing.here", nil)
	unknownForm := submit(lanH, "/p/abc", "nothing.here", urlencoded, "Why=x")
	if unknownCall.Code != 404 || unknownStream.Code != 404 || unknownShard.Code != 404 || unknownForm.Code != 404 {
		t.Fatalf("unknown names: %d %d %d %d, want 404", unknownCall.Code, unknownStream.Code, unknownShard.Code, unknownForm.Code)
	}
	web.Views["about"] = lan.Views["about"]
	for _, h := range []struct {
		name, page string
		h          http.Handler
	}{{"lan", "/p/abc", lanH}, {"web", "/t/about", webH}} {
		unknownForm := submit(h.h, h.page, "nothing.here", urlencoded, "Message=x")
		if h.name == "lan" {
			sameAnswer(t, "lan: call of admin.ban", call(h.h, "admin.ban", signedIn), unknownCall)
			sameAnswer(t, "lan: stream admin.feed", stream(h.h, "admin.feed", signedIn), unknownStream)
			sameAnswer(t, "lan: shard admin.stats", shard(h.h, "admin.stats", signedIn), unknownShard)
			sameAnswer(t, "lan: form admin.purge", submit(h.h, "/p/abc", "admin.purge", urlencoded, "Why=x"), unknownForm)
			// Checked before the content type: 404, not 415.
			sameAnswer(t, "lan: multipart form admin.upload", submit(h.h, "/p/abc", "admin.upload", "multipart/form-data; boundary=x", "--x--\r\n"), unknownForm)
			sameAnswer(t, "lan: call of share.open, attached by web", call(h.h, "share.open", nil), unknownCall)
		}
		sameAnswer(t, h.name+": call of misc.ping", call(h.h, "misc.ping", nil), unknownCall)
		sameAnswer(t, h.name+": shard misc.stats", shard(h.h, "misc.stats", nil), unknownShard)
		sameAnswer(t, h.name+": form misc.contact", submit(h.h, h.page, "misc.contact", urlencoded, "Message=x"), unknownForm)
	}
	sameAnswer(t, "web: call of lan.open", call(webH, "lan.open", nil), unknownCall)
	if got := admin.Runs.Load() + misc.Runs.Load(); got != runs {
		t.Errorf("functions ran %d times", got-runs)
	}
	// The same names through their own tree's handler.
	if rw := call(webH, "admin.ban", signedIn); rw.Code != 200 {
		t.Errorf("web: admin.ban signed in: %d %q", rw.Code, rw.Body)
	}
	if rw := call(webH, "admin.ban", nil); rw.Code != 403 || rw.Body.String() != "admin only\n" {
		t.Errorf("web: admin.ban signed out: %d %q, want the middleware's 403", rw.Code, rw.Body)
	}
	if rw := stream(webH, "admin.feed", signedIn); rw.Code != 200 {
		t.Errorf("web: admin.feed: %d %q", rw.Code, rw.Body)
	}
	if rw := shard(webH, "admin.stats", signedIn); rw.Code != 200 {
		t.Errorf("web: admin.stats: %d %q", rw.Code, rw.Body)
	}
	if rw := call(lanH, "lan.open", nil); rw.Code != 200 {
		t.Errorf("lan: lan.open: %d %q", rw.Code, rw.Body)
	}
	// The content type check follows the lookup: a form of the tree with a
	// file field takes only multipart, which another tree's name never
	// reaches (TestOtherTreesUploadFormBeforeContentType).
	web.Views["form"] = func() templ.Component { return templ.Raw("form") }
	if rw := send(webH, http.MethodPost, "/admin/t/form?_form=admin.upload", urlencoded, "Name=x", signedIn); rw.Code != 415 {
		t.Errorf("web: urlencoded admin.upload: %d, want 415", rw.Code)
	}
}

// A handler wrapped by another keeps its tree: the tree is set inside it.
func TestWrappedHandlers(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/", lanH)
	for _, w := range []struct {
		name   string
		h      http.Handler
		prefix string
	}{
		{"StripPrefix", http.StripPrefix("/lan", lanH), "/lan"},
		{"TimeoutHandler", http.TimeoutHandler(lanH, time.Minute, "timeout"), ""},
		{"outer mux", mux, ""},
	} {
		do := func(name string) *httptest.ResponseRecorder {
			return send(w.h, http.MethodPost, w.prefix+"/_templstack/call/"+name, "application/json", "[]", runtimeRequest)
		}
		if rw := do("admin.ban"); rw.Code != 404 {
			t.Errorf("%s: admin.ban: %d, want 404", w.name, rw.Code)
		}
		if rw := do("lan.open"); rw.Code != 200 {
			t.Errorf("%s: lan.open: %d %q, want 200", w.name, rw.Code, rw.Body)
		}
	}
}

// A tree the program did not register serves nothing.
func TestForgedTree(t *testing.T) {
	forged := &gen.RouteTree{Spec: gen.TreeSpec{Name: web.Path, Path: web.Path, Package: "web", Pages: []string{"/admin"}}}
	assets := gen.Assets()
	page := gen.FormPost(gen.Route(func(*http.Request) templ.Component { return templ.Raw("page") }, nil))
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = gen.InTree(r, forged)
		if strings.HasPrefix(r.URL.Path, gen.AssetsPath) {
			assets.ServeHTTP(w, r)
			return
		}
		page.ServeHTTP(w, r)
	})
	runs := admin.Runs.Load()
	for what, rw := range map[string]*httptest.ResponseRecorder{
		"call of admin.ban": call(h, "admin.ban", signedIn),
		"stream admin.feed": stream(h, "admin.feed", signedIn),
		"shard admin.stats": shard(h, "admin.stats", signedIn),
		"form admin.purge":  submit(h, "/admin", "admin.purge", urlencoded, "Why=x"),
		"shard web.clock":   shard(h, "web.clock", nil),
	} {
		if rw.Code != 404 {
			t.Errorf("forged tree: %s: %d, want 404", what, rw.Code)
		}
	}
	if admin.Runs.Load() != runs {
		t.Error("forged tree: a function of admin ran")
	}
	if rw := get(h, "/_templstack/exprs.js"); rw.Body.String() != "import * as $ from \"./expr.js\";\nexport default {};\n" {
		t.Errorf("forged tree: exprs.js %q, want an empty table", rw.Body)
	}
	if rw := get(h, "/_templstack/pages.js"); rw.Body.String() != "export default null;\n" {
		t.Errorf("forged tree: pages.js %q, want null, not its own list", rw.Body)
	}
}

func TestAttachedPackages(t *testing.T) {
	runs := ban.Runs.Load()
	if rw := call(webH, "share.open", nil); rw.Code != 200 {
		t.Errorf("share.open, attached at the root without middleware: %d %q", rw.Code, rw.Body)
	}
	for name, rw := range map[string]*httptest.ResponseRecorder{
		"call of ban.user": call(webH, "ban.user", nil),
		"shard ban.list":   shard(webH, "ban.list", nil),
		"shard audit.log":  shard(webH, "audit.log", nil),
	} {
		if rw.Code != 403 || rw.Body.String() != "admin only\n" {
			t.Errorf("signed out: %s: %d %q, want the answer of RequireAdmin", name, rw.Code, rw.Body)
		}
	}
	if ban.Runs.Load() != runs {
		t.Error("a function of ban ran for a signed-out request")
	}
	if rw := call(webH, "ban.user", signedIn); rw.Code != 200 {
		t.Errorf("signed in: ban.user: %d %q", rw.Code, rw.Body)
	}
	if rw := shard(webH, "audit.log", signedIn); rw.Code != 200 {
		t.Errorf("signed in: audit.log: %d %q", rw.Code, rw.Body)
	}
	// A form of the attached package, submitted on a page without the
	// middleware of admin.
	runs = ban.Runs.Load()
	web.Views["about"] = func() templ.Component { return templ.Raw("about") }
	if rw := submit(webH, "/t/about", "ban.reason", urlencoded, "Why=x"); rw.Code != 404 || ban.Runs.Load() != runs {
		t.Errorf("ban.reason on /t/about: %d, ran %d; want 404, no run", rw.Code, ban.Runs.Load()-runs)
	}
	// Its shard placed on a page outside the directory.
	log := len(logs.String())
	web.Views["banlist"] = func() templ.Component { return ban.List.Component() }
	if rw := get(webH, "/t/banlist"); rw.Code != 500 || !strings.Contains(logs.String()[log:], `ui: shard \"ban.list\" is behind the middleware of `) {
		t.Errorf("ban.list on /t/banlist: %d, log %q; want 500 naming the middleware", rw.Code, logs.String()[log:])
	}
}

// bodyRuns counts the runs of TestDeclaredOutsideInitialization.
var bodyRuns atomic.Int64

// Declarations created outside package initialization belong to no tree:
// in a request, in a test body, alone or after other requests.
func TestDeclaredOutsideInitialization(t *testing.T) {
	if rw := get(webH, "/late"); rw.Code != 200 {
		t.Fatalf("/late: %d", rw.Code)
	}
	if rw := call(webH, "late.ping", nil); rw.Code != 404 {
		t.Errorf("late.ping, created in a request: %d, want 404", rw.Code)
	}
	// A name of this run's own: a second run (-count=2) creates another.
	name := "fixture.body" + strconv.Itoa(int(bodyRuns.Add(1)))
	ui.NewProc0(name, func(*ui.Cx) string { return "ran" })
	for range 2 {
		if rw := call(webH, name, nil); rw.Code != 404 {
			t.Errorf("%s, created in a test body: %d, want 404", name, rw.Code)
		}
		call(lanH, "lan.open", nil)
	}
}

func TestRefreshNamesOfOtherTreesDropped(t *testing.T) {
	rw := call(lanH, "lan.refresh", nil)
	if got := rw.Header().Get("X-Templstack-Refresh"); rw.Code != 200 || got != "lan.list" {
		t.Errorf("lan.refresh: %d, refresh %q; want lan.list only", rw.Code, got)
	}
}

func TestPlainHTTPListener(t *testing.T) {
	hosts, plain := ui.Hosts(lanH, "192.168.1.5:8081"), ui.PlainHTTP(lanH, "192.168.1.5:8081")
	do := func(h http.Handler, name, host, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "http://"+host+"/_templstack/call/"+name, strings.NewReader("[]"))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Origin", origin)
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		return rw
	}
	runs := lan.Runs.Load()
	for _, h := range []http.Handler{hosts, plain} {
		if rw := do(h, "lan.open", "evil.example:8081", "http://evil.example:8081"); rw.Code != 403 || rw.Header().Get("Set-Cookie") != "" || lan.Runs.Load() != runs {
			t.Errorf("rebound name: %d %v; want 403, nothing run", rw.Code, rw.Header())
		}
		if rw := do(h, "lan.open", "192.168.1.5:8081", "http://192.168.1.5:8081"); rw.Code != 200 {
			t.Errorf("call from the LAN page: %d %q", rw.Code, rw.Body)
		}
		runs = lan.Runs.Load()
	}
	// Without the wrapper, any Host is served as before. Host example.com,
	// the one every other test uses: this request may be the first plain one
	// of the process, and the once-per-process warning it logs is the one
	// TestPlainHTTPReported looks for.
	unwrapped := httptest.NewRecorder()
	lanH.ServeHTTP(unwrapped, httptest.NewRequest(http.MethodGet, "http://example.com/p/abc", nil))
	if unwrapped.Code != 200 {
		t.Errorf("handler without ui.Hosts, Host example.com: %d, want 200", unwrapped.Code)
	}
	rw := do(hosts, "lan.theme", "192.168.1.5:8081", "http://192.168.1.5:8081")
	cookie := rw.Header().Get("Set-Cookie")
	if !strings.HasPrefix(cookie, "__Host-theme=") || !strings.HasSuffix(cookie, "; Path=/; HttpOnly; Secure; SameSite=Lax") || strings.Contains(cookie, "Domain") || strings.Contains(cookie, "8081") {
		t.Errorf("cookie set on plain HTTP: %q", cookie)
	}
	// Declared plain HTTP, the cookie goes without the prefix and Secure.
	rw = do(plain, "lan.theme", "192.168.1.5:8081", "http://192.168.1.5:8081")
	if cookie := rw.Header().Get("Set-Cookie"); !strings.HasPrefix(cookie, "theme=") || !strings.HasSuffix(cookie, "; Path=/; HttpOnly; SameSite=Lax") || strings.Contains(cookie, "Domain") {
		t.Errorf("cookie set on plain HTTP declared: %q", cookie)
	}
}
