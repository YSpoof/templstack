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
