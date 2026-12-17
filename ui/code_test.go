package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// codeTestGuard is the middleware of the tests' guarded package; a
// declared function, as generated handlers pass.
func codeTestGuard(next http.Handler) http.Handler { return next }

// A table whose package gets its chain after the tree's exprs.js was built
// moves out of it into the module of its group.
func TestCodeChainRegisteredLate(t *testing.T) {
	const root = "example.com/codelate"
	var s treeSet
	tree := s.addTree(link.TreeSpec{Name: root, Path: root})
	pkgs := []string{uiPkg + "/gen", root + "/admin", "runtime"}
	s.add(item{scriptKind, "c1a7e001"}, pkgs, []string{root + "/admin"})
	s.add(item{scriptKind, "c1a7e002"}, []string{uiPkg + "/gen", root, "runtime"}, []string{root})
	guardItem(item{scriptKind, "c1a7e001"}, pkgs)
	registry.Lock()
	if registry.sources == nil {
		registry.sources = map[string]string{}
	}
	registry.sources["c1a7e001"], registry.sources["c1a7e002"] = `[[() => "guardedLate", []]]`, `[[() => "publicLate", []]]`
	registry.Unlock()

	before := s.codeOf(tree)
	if body := string(before.exprs.body); !strings.Contains(body, "guardedLate") || !strings.Contains(body, "publicLate") || len(before.modules) != 0 {
		t.Fatalf("before the chain: exprs.js %s, %d modules", body, len(before.modules))
	}
	registerChain(nil, root+"/admin", codeTestGuard)
	after := s.codeOf(tree)
	if body := string(after.exprs.body); strings.Contains(body, "guardedLate") || !strings.Contains(body, "publicLate") {
		t.Errorf("after the chain: exprs.js %s", body)
	}
	module := after.modules[codeName(root+"/admin")]
	if module == nil || !strings.Contains(string(module.file.body), "guardedLate") || strings.Contains(string(module.file.body), "publicLate") {
		t.Errorf("after the chain: modules %v", after.modules)
	}
	if module != nil && guardOf(module.chain) != root+"/admin" {
		t.Errorf("module served behind %q", guardOf(module.chain))
	}
}

func TestCodeName(t *testing.T) {
	sum := sha256.Sum256([]byte("example.com/app/admin"))
	if got, want := codeName("example.com/app/admin"), "code-"+hex.EncodeToString(sum[:12])+".js"; got != want || !codeFile.MatchString(got) {
		t.Errorf("codeName %q, want %q", got, want)
	}
	for _, name := range []string{"code-0123456789abcdef01234567.js.map", "code-0123456789ABCDEF01234567.js", "code-0123.js", "xcode-0123456789abcdef01234567.js"} {
		if codeFile.MatchString(name) {
			t.Errorf("%q taken for a code module", name)
		}
	}
}

// codeTestResolve is a middleware that guards no code.
func codeTestResolve(next http.Handler) http.Handler { return next }

// A public-code link groups no code: below it, a guard groups its own;
// above it, the guard keeps the code of the packages below, as if the
// link were not marked; and a package registered again with its code
// grouped otherwise panics.
func TestCodeGroupOfPublicCode(t *testing.T) {
	root := &link.Middleware{Package: "r", Own: []func(http.Handler) http.Handler{codeTestResolve}, PublicCode: true}
	kit := &link.Middleware{Parent: root, Package: "r/kit"}
	section := &link.Middleware{Parent: root, Package: "r/s", Own: []func(http.Handler) http.Handler{codeTestGuard}}
	inner := &link.Middleware{Parent: section, Package: "r/s/p", Own: []func(http.Handler) http.Handler{codeTestResolve}, PublicCode: true}
	below := &link.Middleware{Parent: inner, Package: "r/s/p/x"}
	for _, c := range []struct {
		m, want *link.Middleware
	}{
		{root, nil}, {kit, nil}, {section, section}, {inner, section}, {below, section},
	} {
		if got := codeGroupOf(c.m); got != c.want {
			t.Errorf("code group of %s: %v, want %v", c.m.Package, got, c.want)
		}
	}
	if got := flatten(codeGroupOf(section)); !startsWith(got, []func(http.Handler) http.Handler{codeTestResolve, codeTestGuard}) || len(got) != 2 {
		t.Errorf("a section's module is served behind %d middleware, want the root's and its own", len(got))
	}
	registerPublicCodeChain(nil, "example.com/publictwice", codeTestResolve)
	defer func() {
		if recover() == nil {
			t.Error("a package registered again with its code guarded: no panic")
		}
	}()
	registerChain(nil, "example.com/publictwice", codeTestResolve)
}

// Code of two packages behind the same middleware, one marked public-code
// and one not, is refused in either order, as register refuses a package
// registered again with its code grouped otherwise: the first package
// found never decides the group.
func TestResolveCodeGroups(t *testing.T) {
	const public, guarded = "example.com/resolvegroups/public", "example.com/resolvegroups/guarded"
	registerPublicCodeChain(nil, public, codeTestResolve)
	registerChain(nil, guarded, codeTestResolve)
	guards.Lock()
	defer guards.Unlock()
	for _, pkgs := range [][]string{{public, guarded}, {guarded, public}} {
		o := &origin{pkgs: pkgs}
		if msg := resolve(item{scriptKind, "resolveGroups"}, o); msg == "" || o.chain != conflicted {
			t.Errorf("code of %v: chain %v, message %q, want refused", pkgs, o.chain, msg)
		}
	}
}

// CodeRequest is true for a GET or HEAD of a code module's or a page
// view's address, the form Assets serves, a name of no module included,
// and false for every
// other request: the framework's other paths and files, other methods, and
// the module's name in any form Assets does not serve as a module.
func TestCodeRequest(t *testing.T) {
	dir := AssetsPath + runtimeDir() + "/"
	module := dir + codeName("example.com/app/admin")
	for _, c := range []struct{ method, target string }{
		{"GET", module}, {"HEAD", module}, {"GET", module + "?v=1"},
		{"GET", dir + "code-000000000000000000000000.js"},
		{"GET", dir + "view-000000000000000000000000.js"}, {"HEAD", dir + "view-000000000000000000000000.js"},
	} {
		if !CodeRequest(httptest.NewRequest(c.method, c.target, nil)) {
			t.Errorf("%s %s: not a code request", c.method, c.target)
		}
	}
	others := []struct{ method, target string }{
		{"POST", module}, {"PUT", module}, {"OPTIONS", module},
		{"GET", AssetsPath + codeName("example.com/app/admin")},
		{"GET", "/" + codeName("example.com/app/admin")},
		{"GET", AssetsPath + "runtime-000000000000000000000000/" + codeName("example.com/app/admin")},
		{"GET", dir + "code-%30123456789abcdef01234567.js"},
		{"GET", dir + "code-0123456789ABCDEF01234567.js"},
		{"GET", dir + "sub/" + codeName("example.com/app/admin")},
		{"POST", dir + "view-000000000000000000000000.js"}, {"GET", dir + "view-%30000000000000000000000.js"},
		{"GET", callPath + "admin.purge"}, {"POST", callPath + "admin.purge"},
		{"GET", shardPath + "admin.stats"}, {"POST", shardPath + "admin.stats"},
		{"GET", streamPath + "admin.feed"}, {"GET", livePath}, {"GET", devEventsPath},
		{"GET", AssetsPath + workerFile}, {"GET", AssetsPath + workerBuildFile},
		{"GET", AssetsPath + stylesFile}, {"GET", AssetsPath + stylesPrefix + "0123456789abcdef01234567" + stylesSuffix},
		{"GET", "/admin"}, {"POST", "/admin?_form=save"}, {"GET", "/"},
	}
	for name := range staticAssets() {
		others = append(others, struct{ method, target string }{"GET", AssetsPath + name}, struct{ method, target string }{"GET", dir + name})
	}
	for _, name := range []string{"exprs.js", "pages.js", contentName("exprs", exprsAsset()), contentName("pages", pagesAsset())} {
		others = append(others, struct{ method, target string }{"GET", AssetsPath + name}, struct{ method, target string }{"GET", dir + name})
	}
	for _, c := range others {
		if CodeRequest(httptest.NewRequest(c.method, c.target, nil)) {
			t.Errorf("%s %s: taken for a code request", c.method, c.target)
		}
	}
}

// The build value covers each tree's code modules, and is the value it was
// before code modules existed for a tree without one.
func TestBuildIdentityCode(t *testing.T) {
	modules := map[string]*asset{"runtime.js": newAsset([]byte("start();"))}
	exprs, pages := newAsset([]byte("export default {};")), newAsset([]byte(`export default ["/"];`))
	tree := func(code string) treeFile { return treeFile{path: webRoot, exprs: exprs, pages: pages, code: code} }
	if buildIdentity(modules, exprs, pages, "", tree("a")) == buildIdentity(modules, exprs, pages, "", tree("b")) {
		t.Error("other guarded code: same build value")
	}
	h := sha256.New()
	fmt.Fprintf(h, "runtime.js\x00%s\x00", modules["runtime.js"].etag)
	fmt.Fprintf(h, "exprs.js\x00%s\x00pages.js\x00%s\x00", exprs.etag, pages.etag)
	fmt.Fprintf(h, "tree\x00%s\x00exprs.js\x00%s\x00pages.js\x00%s\x00", webRoot, exprs.etag, pages.etag)
	if got, want := buildIdentity(modules, exprs, pages, "", tree("")), hex.EncodeToString(h.Sum(nil)[:12]); got != want {
		t.Errorf("without code modules: %s, want the value of before, %s", got, want)
	}
}

func TestWarnUnhashedGuardedCode(t *testing.T) {
	log := captureCallLog(t)
	var s treeSet
	s.warnUnhashed("abc", 1, true)
	s.warnUnhashed("", 1, false)
	if log.Len() != 0 {
		t.Errorf("a digest, or no guarded code: logged %q", log.String())
	}
	s.warnUnhashed("", 1, true)
	if !strings.Contains(log.String(), "guarded section's code") {
		t.Errorf("guarded code without a digest: logged %q", log.String())
	}
}

// A chain registered without a route tree (gen.Chain written by hand): the
// program serves every table in exprs.js and no code module, so a render
// names none and checks no chain.
func TestCodeWithoutATree(t *testing.T) {
	const pkg = "example.com/codenotree/admin"
	registerChain(nil, pkg, codeTestGuard)
	guardItem(item{scriptKind, "c0de0001"}, []string{uiPkg + "/gen", pkg, "runtime"})
	rc := &render.Context{}
	rc.KeepTable()
	ctx := render.With(context.Background(), rc)
	rc.Request = httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	if err := useCode(ctx, "c0de0001"); err != nil || rc.Code() != nil {
		t.Errorf("useCode: %v, names %v", err, rc.Code())
	}
}
