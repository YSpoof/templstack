package codetest_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/codetest/open"
	"github.com/yspoof/templstack/ui/internal/codetest/open/kit"
	"github.com/yspoof/templstack/ui/internal/codetest/open/members"
	"github.com/yspoof/templstack/ui/internal/codetest/open/members/admin"
)

// openH is the handler of the tree whose root middleware, Resolve, is
// marked publiccode.
var openH = open.Handler(true)

// openConstants are the strings only one table of open holds, by group:
// the directory whose module holds them, "" for exprs.js.
var openConstants = map[string][]string{
	"":              {open.Constant, kit.Constant},
	"members":       {members.Constant},
	"members/admin": {admin.Constant},
}

// openModuleURL returns the address of the code module the directory dir
// below open's root would have, "" for the root.
func openModuleURL(dir string) string {
	sum := sha256.Sum256([]byte(path.Join(open.Path, dir)))
	return runtimeDir() + "code-" + hex.EncodeToString(sum[:12]) + ".js"
}

// openAddresses lists every address a visitor can ask open for.
func openAddresses(t *testing.T) []string {
	t.Helper()
	list := append(frameworkAddresses(t), "/", "/nothing", "/leak/root", "/leak/kit", "/leak/members", "/leak/admin", "/members", "/members/admin")
	for _, dir := range []string{"", "kit", "members", "members/admin"} {
		list = append(list, openModuleURL(dir))
	}
	return list
}

// Under a root whose middleware is marked publiccode, the root's group has
// no module: its code, and that of a package below without middleware of
// its own, is in exprs.js, and a page of it names no module, so its
// document load makes no code request. A guarded section below keeps its
// module, served through the whole chain from the root, and its render
// rule.
func TestPublicCodeRoot(t *testing.T) {
	for _, target := range []string{runtimeDir() + "exprs.js", "/_templstack/exprs.js"} {
		holdsOf(t, openConstants, target, serve(openH, http.MethodGet, target).Body.String(), "")
	}
	runs := open.Runs.Load()
	for _, dir := range []string{"", "kit"} {
		if rw := serve(openH, http.MethodGet, openModuleURL(dir), as("admin")); rw.Code != http.StatusNotFound {
			t.Errorf("module of %q: %d, want 404", dir, rw.Code)
		}
	}
	if got := open.Runs.Load() - runs; got != 0 {
		t.Errorf("the root's middleware ran %d times for modules that do not exist", got)
	}

	page := serve(openH, http.MethodGet, "/")
	if body := page.Body.String(); page.Code != 200 || len(tableCode(t, body)) != 0 || strings.Contains(body, "code-") {
		t.Errorf("/: %d, names code modules: %s", page.Code, body)
	}
	if got := open.Runs.Load() - runs; got != 1 {
		t.Errorf("a document load of / ran the root's middleware %d times, want 1", got)
	}

	for _, c := range []struct {
		dir, user string
		status    int
		want      []string
	}{
		{"members", "", http.StatusUnauthorized, nil},
		{"members", "bob", 200, []string{"members"}},
		{"members/admin", "bob", http.StatusNotFound, nil},
		{"members/admin", "admin", 200, []string{"members/admin"}},
	} {
		runs := open.Runs.Load()
		rw := serve(openH, http.MethodGet, openModuleURL(c.dir), as(c.user))
		if rw.Code != c.status {
			t.Errorf("module of %s for %q: %d, want %d", c.dir, c.user, rw.Code, c.status)
		}
		holdsOf(t, openConstants, "module of "+c.dir+" for "+c.user, rw.Body.String(), c.want...)
		if got := open.Runs.Load() - runs; got != 1 {
			t.Errorf("module of %s: the root's middleware ran %d times, want 1", c.dir, got)
		}
	}

	if got := tableCode(t, serve(openH, http.MethodGet, "/members", as("bob")).Body.String()); !slices.Equal(got, []string{path.Base(openModuleURL("members"))}) {
		t.Errorf("/members names %v", got)
	}
	for _, c := range []struct {
		target string
		status int
	}{
		{"/leak/root", 200}, {"/leak/kit", 200}, {"/leak/members", 500}, {"/leak/admin", 500},
	} {
		if rw := serve(openH, http.MethodGet, c.target, as("admin")); rw.Code != c.status {
			t.Errorf("%s: %d, want %d", c.target, rw.Code, c.status)
		}
	}
}

// The tree marked publiccode at the root serves the same exprs.js, and the
// same table on /, as the same tree without middleware at the root, which
// the test of package open serves.
func TestPublicCodeRootAsWithoutMiddleware(t *testing.T) {
	want, err := os.ReadFile(path.Join("open", open.Reference))
	if err != nil {
		t.Fatal(err)
	}
	if got := open.Public(openH); got != string(want) {
		t.Errorf("served\n%s\nwant\n%s", got, want)
	}
}

// What a middleware sees of a code request: the method and the module's
// path, no path value, the browser's Sec-Fetch-Dest, the pattern the
// request arrived with (the framework's files are served before the tree's
// mux, which sets none), and CodeRequest true. A page's request carries the
// tree mux's pattern and is no code request.
func TestCodeRequestSeenByMiddleware(t *testing.T) {
	module := openModuleURL("members")
	outer := http.NewServeMux()
	outer.Handle("/", openH)
	open.Seen()
	script := func(r *http.Request) { r.Header.Set("Sec-Fetch-Dest", "script") }
	serve(openH, http.MethodGet, module, as("bob"), script)
	serve(openH, http.MethodHead, module, as("bob"), script)
	serve(outer, http.MethodGet, module, as("bob"), script)
	serve(openH, http.MethodGet, "/leak/kit")
	// exprs.js under its content name is public: no middleware runs for it.
	sum := sha256.Sum256(serve(openH, http.MethodGet, "/_templstack/exprs.js").Body.Bytes())
	if rw := serve(openH, http.MethodGet, runtimeDir()+"exprs-"+hex.EncodeToString(sum[:12])+".js", as("bob")); rw.Code != http.StatusOK {
		t.Errorf("exprs.js under its content name: %d", rw.Code)
	}
	want := []open.Sight{
		{Pattern: "", Path: module, Method: "GET", Dest: "script", Code: true},
		{Pattern: "", Path: module, Method: "HEAD", Dest: "script", Code: true},
		{Pattern: "/", Path: module, Method: "GET", Dest: "script", Code: true},
		{Pattern: "GET /leak/{name}", Path: "/leak/kit", Method: "GET", Name: "kit"},
	}
	if got := open.Seen(); !slices.Equal(got, want) {
		t.Errorf("saw %+v, want %+v", got, want)
	}
}
