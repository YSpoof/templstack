package templgen

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/routes"
)

// The middleware rule of components of other packages: the code of a
// package below middleware that guards code is served only to requests that
// passed that middleware (code modules, ui/code.go). A block renders a
// component of another package in the browser only when every request that
// renders the block passed the middleware that guards the component's
// tables: the block's package is served at or below the directory of that
// middleware, in the same route tree, so its own tables are guarded by the
// same chain or a longer one. A page's view, whose module names one code
// module, only when the component's tables are guarded by the view's own
// code group or by none. Otherwise the call stops the block or the view,
// which stays rendered on the server, as before components of other
// packages rendered in the browser. A package that belongs to no route
// tree, neither in its directories nor attached by one, is guarded by
// none.

// treeGuards is a route tree read for the middleware of its packages, or
// the error that kept it from being read.
type treeGuards struct {
	out *routes.Output
	err error
}

// guardWhy is why a package's code may not be rendered by a block or a
// view: the middleware and the reason, or the root of a route tree that
// does not generate, whose middleware cannot be read. The tree's own error
// is no part of it: generating the tree reports that.
type guardWhy struct{ guard, tree string }

// stop returns the stop of a call or a placement of the package pkg: the
// format, given name, pkg and the middleware, for a guard; the unread
// format, given name, pkg and the tree, for a tree that does not generate.
func (w guardWhy) stop(format, unread, name, pkg string) string {
	if w.tree != "" {
		return fmt.Sprintf(unread, name, pkg, w.tree)
	}
	return fmt.Sprintf(format, name, pkg, w.guard)
}

// guardStop returns the stop that the tables that the form f of another
// package refers to, or the handles of their own packages that it and the
// forms it calls read (a read that is no marker is no entry of a table),
// put on a block of the file, or a view when page, that calls f as name:
// stopGuarded or stopTreeUnread; or "".
func (r *rewriter) guardStop(f *componentForm, name string, page bool) string {
	here := filepath.Dir(r.f.templPath)
	dirs := map[string]bool{}
	for _, dir := range f.tables {
		if dir != here {
			dirs[dir] = true
		}
	}
	for _, h := range f.handles {
		if h.dir != "" && h.dir != here {
			dirs[h.dir] = true
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		why := r.f.gen.guardOf(dir, r.pkgPath, page, false)
		switch {
		case why.tree != "":
			pkg, _ := ImportPath(dir)
			return fmt.Sprintf(stopTreeUnread, name, pkg, why.tree)
		case why.guard != "":
			return fmt.Sprintf(stopGuarded, name, why.guard)
		}
	}
	return ""
}

// guardOf returns why a block of the package caller, or a view when page,
// may not render the code of the package in dir (stopGuardedCode when
// markup, the code a component's markup is), or the zero value. A block's
// package must be served at or below the guard's directory. A view loads
// the tables of its own code group only, which the guard must be; markup
// it holds itself, served through its group's whole chain, which runs the
// guard when the guard's directory is at or above its group's.
func (g *Generator) guardOf(dir, caller string, page, markup bool) guardWhy {
	callee, err := ImportPath(dir)
	if err != nil {
		return guardWhy{guard: "a package the generator cannot place: " + err.Error()}
	}
	above := routeRoots(dir)
	for _, root := range g.treesOf(dir) {
		t := g.tree(root)
		switch {
		case t.err != nil && !slices.Contains(above, root) && !g.attachedBy(root, callee):
			continue // provably outside the tree: not below it, not attached
		case t.err != nil:
			return guardWhy{tree: root}
		}
		_, guard, in := t.out.CodeGuard(callee)
		if !in || guard == "" {
			continue
		}
		served, own, ok := t.out.CodeGuard(caller)
		switch {
		case page && markup && !routes.Under(own, guard):
			return guardWhy{guard: guard + ", which does not guard the view of this page"}
		case page && !markup && own != guard:
			return guardWhy{guard: guard + ", which is not the code group of the page's view"}
		case !ok || !routes.Under(served, guard):
			return guardWhy{guard: guard + ", which does not run for every page of this package"}
		}
	}
	return guardWhy{}
}

// treesOf returns the roots of the route trees whose middleware may guard
// the package in dir: every one at or above its directory, and every tree
// of its module with a file that attaches packages. The nearest root is not
// enough: a tree in a directory that the walk of the tree above leaves out
// (_tool) is behind the middleware above it at run time, where package ui
// takes the chain of the nearest registered package above (chainFor).
func (g *Generator) treesOf(dir string) []string {
	roots := slices.AppendSeq(routeRoots(dir), maps.Keys(g.attachesOf(dir)))
	slices.Sort(roots)
	return slices.Compact(roots)
}

// attachesOf returns the trees of the module of dir that attach packages,
// with the import paths they attach (attachRoots), read once.
func (g *Generator) attachesOf(dir string) map[string][]string {
	module := moduleRoot(dir)
	if g.attaches[module] == nil {
		g.attaches[module] = attachRoots(module)
	}
	return g.attaches[module]
}

// attachedBy reports whether a //templstack:attach directive of the tree at
// root names the package callee or a package above it, which attaches it
// too.
func (g *Generator) attachedBy(root, callee string) bool {
	return slices.ContainsFunc(g.attachesOf(root)[root], func(p string) bool { return routes.Under(callee, p) })
}

// tree returns the route tree at root, read once.
func (g *Generator) tree(root string) *treeGuards {
	if t, ok := g.guards[root]; ok {
		return t
	}
	t := &treeGuards{}
	t.out, t.err = routesSource(root)
	g.guards[root] = t
	return t
}

// routeRoot returns the root of the route tree of the directory dir, the
// nearest of routeRoots; "" for none.
func routeRoot(dir string) string {
	if roots := routeRoots(dir); len(roots) > 0 {
		return roots[0]
	}
	return ""
}

// routeRoots returns the directories at or above dir that hold RootFile,
// within its module, the nearest first.
func routeRoots(dir string) []string {
	var roots []string
	for d := dir; ; d = filepath.Dir(d) {
		if exists(filepath.Join(d, RootFile)) {
			roots = append(roots, d)
		}
		if IsModuleRoot(d) || filepath.Dir(d) == d {
			return roots
		}
	}
}

// attachRoots returns the roots of the route trees of the module at root
// with a Go file or template that attaches packages, each with the import
// paths its //templstack:attach directives name (attachPaths).
func attachRoots(root string) map[string][]string {
	roots := map[string][]string{}
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && path != root && (SkipDir(d.Name()) || IsModuleRoot(path)):
			return filepath.SkipDir
		case d.IsDir() || !strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, TemplateExt):
			return nil
		}
		content, err := gosrc.ReadRegular(path)
		if err != nil {
			return nil
		}
		if paths, ok := attachPaths(content); ok {
			if r := routeRoot(filepath.Dir(path)); r != "" {
				roots[r] = append(roots[r], paths...)
			}
		}
		return nil
	})
	return roots
}

// attachPaths returns the import paths that the //templstack:attach
// directives of content, a Go file or a template, name, and whether it has
// one: comments above its package clause, as the routes package reads them;
// the bytes elsewhere (in a longer comment, in a string, after the clause)
// are none. A misspelled one counts (markWords), as the tree it stands in
// does not generate and may guard what it names. Content whose start does not parse is read line by
// line to its end, which may find more and never less.
func attachPaths(content []byte) (paths []string, ok bool) {
	add := func(text string) {
		if words := markWords(text); len(words) > 0 && words[0] == "attach" {
			paths, ok = append(paths, words[1:]...), true
		}
	}
	// A template starts as a Go file does: comments, then its clause.
	if f, err := parser.ParseFile(token.NewFileSet(), "", content, parser.PackageClauseOnly|parser.ParseComments); err == nil {
		for _, g := range f.Comments {
			for _, c := range g.List {
				if c.Slash < f.Package {
					add(c.Text)
				}
			}
		}
		return paths, ok
	}
	for line := range strings.Lines(string(content)) {
		add(strings.TrimSpace(line))
	}
	return paths, ok
}
