package ui

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// mainRootGuard is the middleware registered as main in the tests of a
// root named main; a declared function, as generated handlers pass.
func mainRootGuard(next http.Handler) http.Handler { return next }

// A test binary names a root package main by its import path: the chain
// registered as main guards what that package creates, a procedure, a form,
// a resource and an expression table, whether the chain or the tree
// registers first (Go initialises the two package-level variables in
// either order), and the root's table leaves exprs.js for the root's code
// module.
func TestMainRootChainEitherOrder(t *testing.T) {
	for _, c := range []struct {
		name       string
		chainFirst bool
	}{{"chainFirst", true}, {"treeFirst", false}} {
		t.Run(c.name, func(t *testing.T) {
			root := "example.com/mainroot/" + c.name
			t.Cleanup(func() {
				guards.Lock()
				delete(guards.byPkg, "main")
				delete(guards.byPkg, root)
				guards.mainPath = ""
				guards.Unlock()
			})
			table := map[bool]string{true: "a1a1c001", false: "a1a1c002"}[c.chainFirst]
			pkgs := []string{uiPkg + "/gen", root, "runtime"}
			items := []item{
				{procEndpoint.key, root + ".proc"},
				{formEndpoint.key, root + ".form"},
				{resourceEndpoint.key, root + ".resource"},
				{scriptKind, table},
				{procEndpoint.key, root + "/x.below"},
				{procEndpoint.key, root + ".both"},
			}
			// The creating packages of each item: the root's, but for a
			// package below the root without a chain of its own (one the
			// generator did not see), and for frames that name the root
			// both as main and by its import path.
			creators := map[string][]string{
				root + "/x.below": {uiPkg + "/gen", root + "/x", "runtime"},
				root + ".both":    {uiPkg + "/gen", "main", root, "runtime"},
			}
			guard := func(it item) {
				if p, ok := creators[it.name]; ok {
					guardItem(it, p)
					return
				}
				guardItem(it, pkgs)
			}
			var s treeSet
			tree := s.addTree(link.TreeSpec{Name: "main", Path: root})
			s.add(item{scriptKind, table}, pkgs, []string{root})
			registry.Lock()
			if registry.sources == nil {
				registry.sources = map[string]string{}
			}
			registry.sources[table] = `[[() => "mainRootCode", []]]`
			registry.Unlock()

			var chain *link.Middleware
			if c.chainFirst {
				chain = registerChain(nil, "main", mainRootGuard)
			}
			guard(items[0]) // created between the two
			mainRoot(root)
			for _, it := range items[1:] {
				guard(it)
			}
			if !c.chainFirst {
				chain = registerChain(nil, "main", mainRootGuard)
			}

			for _, it := range items {
				if got := chainOf(it.kind, it.name); got != chain {
					t.Errorf("%s %s: chain %v, want main's", it.kind, it.name, got)
				}
			}
			code := s.codeOf(tree)
			if body := string(code.exprs.body); strings.Contains(body, "mainRootCode") {
				t.Errorf("exprs.js holds the root's code: %s", body)
			}
			if module := code.modules[codeName("main")]; module == nil || !strings.Contains(string(module.file.body), "mainRootCode") {
				t.Errorf("no module of main holds the root's code: %v", code.modules)
			}
		})
	}
}
