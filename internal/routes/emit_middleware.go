package routes

import (
	"fmt"
	"go/build"
	"go/build/constraint"
	"io"
	"slices"
	"strconv"
	"strings"
)

// middlewareOf returns the middleware that serves d, outermost first: that
// of the root down to d's own.
func middlewareOf(d *dir) []*fn {
	var out []*fn
	for ; d != nil; d = d.parent {
		if d.middleware != nil {
			out = append(out, d.middleware)
		}
	}
	slices.Reverse(out)
	return out
}

// guarded returns the directories that register a middleware chain, by
// their import path: every directory with Go files at or below one that
// declares middleware. The root's handler imports each one's package that
// it can (importable), so that the procedures and shards its code creates
// exist before the first request.
func (t *tree) guarded() []*dir {
	var out []*dir
	for _, d := range t.dirs {
		if len(d.Files) > 0 && len(middlewareOf(d)) > 0 {
			out = append(out, d)
		}
	}
	return out
}

// importable reports whether the root package can import d's package: not
// the root itself, not a command, not below an internal directory of the
// tree, with a file that no build constraint leaves out, and not importing
// the root, directly or through other packages. Code of another package
// below middleware is still behind its chain once whatever imports it runs.
func (t *tree) importable(d *dir) bool {
	return d.Rel != "" && d.Package != "main" &&
		!slices.Contains(strings.Split(d.Rel, "/"), "internal") &&
		slices.ContainsFunc(d.Files, unconstrained) &&
		t.importChain(d.ImportPath, t.dirs[0].ImportPath) == nil
}

// unconstrained reports whether every build includes f: it has no build
// constraint line and no operating system or architecture in its name.
func unconstrained(f File) bool {
	for _, g := range f.Syntax.Comments {
		for _, c := range g.List {
			if c.Pos() < f.Syntax.Package && (constraint.IsGoBuild(c.Text) || constraint.IsPlusBuild(c.Text)) {
				return false
			}
		}
	}
	if !strings.HasSuffix(f.Name, ".go") {
		return true // a template, whose Go file ends in _templ.go
	}
	// A context of no known system matches a name only without one.
	none := build.Context{GOOS: "none", GOARCH: "none", OpenFile: func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("package p")), nil
	}}
	ok, err := none.MatchFile("", f.Name)
	return ok && err == nil
}

// chainImports returns the imports of the directories that register a
// chain but hold nothing the handler calls: blank, as only their
// initialization is needed.
func (e *emitter) chainImports() []importSpec {
	var out []importSpec
	for _, d := range e.t.guarded() {
		if e.aliases[d] == "" && e.t.importable(d) {
			out = append(out, importSpec{"_", d.ImportPath})
		}
	}
	return out
}

// nameChains names the variable of each directory that registers a chain
// after the directory (see nameOf).
func (e *emitter) nameChains() {
	e.chains = map[*dir]string{}
	for _, d := range e.t.guarded() {
		e.chains[d] = nameOf("templstackM", d.Rel)
	}
}

// chainVar returns the variable of the chain that serves d: d's own, or,
// for a directory without Go files, that of the nearest directory above
// it, whose middleware is the same. It is "" when no middleware serves d.
func (e *emitter) chainVar(d *dir) string {
	for ; d != nil; d = d.parent {
		if v := e.chains[d]; v != "" {
			return v
		}
	}
	return ""
}

// chainExpr writes the chain that serves d as an argument: its variable, or
// nil when no middleware serves d; d is nil for what is above the root.
func (e *emitter) chainExpr(d *dir) string {
	if v := e.chainVar(d); v != "" {
		return v
	}
	return "nil"
}

// behind returns what a handler of d is written between to put it behind
// d's middleware, or two empty strings when no middleware serves d.
func (e *emitter) behind(d *dir) (start, end string) {
	if v := e.chainVar(d); v != "" {
		return e.support + ".Behind(" + v + ", ", ")"
	}
	return "", ""
}

// routeBehind is behind for the handler of a route: with nil for no
// middleware, so that the route's middleware, none included, comes before
// an answer of the route handler (gen.RouteAnswer).
func (e *emitter) routeBehind(d *dir) (start, end string) {
	return e.support + ".Behind(" + e.chainExpr(d) + ", ", ")"
}

// middlewareKey identifies the middleware that serves d, for comparing two
// directories: equal keys, equal chains.
func (e *emitter) middlewareKey(d *dir) string {
	var refs []string
	for _, f := range middlewareOf(d) {
		refs = append(refs, e.ref(f))
	}
	return strings.Join(refs, ", ")
}

// missingCases returns the directories templstackMissing tests the path
// against: those whose middleware differs from the directory's above, by
// the rule of the error pages.
func (e *emitter) missingCases() []notFoundCase {
	return e.pathCases(e.middlewareKey)
}

// notFound returns the handler that serves a path that names no page: the
// error pages alone, or, when middleware serves such a path,
// templstackMissing.
func (e *emitter) notFound() string {
	if e.chainVar(e.t.dirs[0]) == "" && len(e.missingCases()) == 0 {
		return e.support + ".RouteNotFound(templstackNotFound)"
	}
	return "templstackMissing(r)"
}

// middleware writes the chains of the tree's directories, each with the
// error pages that serve its directory, and templstackMissing; nothing for
// a tree without middleware. The chains are
// one declaration each, not a block, which gofmt would align on the longest
// name.
func (e *emitter) middleware() {
	if len(e.chains) == 0 {
		return
	}
	b := &e.b
	b.WriteString(`// The middleware of each directory at or below one that declares some,
// outermost first. Procedures and shards created by code of the directory's
// package are served behind it too.
`)
	for _, d := range e.t.guarded() {
		args := []string{e.chainExpr(d.parent), strconv.Quote(d.runtimePath())}
		chain := "Chain"
		if d.middleware != nil {
			args = append(args, e.ref(d.middleware))
			if d.middleware.word == publicCode {
				chain = "PublicCodeChain" // its middleware guards no code
			}
		}
		// With the error pages that serve d, which ui.ErrorPage renders
		// for its middleware.
		fmt.Fprintf(b, "var %s = %s.ChainErrorPages(%s.%s(%s), %s)\n", e.chains[d], e.support, e.support, chain, strings.Join(args, ", "), e.errorPagesOf(d))
	}
	b.WriteString("\n")
	if e.notFound() != "templstackMissing(r)" {
		return
	}
	fmt.Fprintf(b, `// templstackMissing serves a path that names no page, behind the middleware
// of the deepest directory, not a group, whose URL starts the path.
func templstackMissing(%s *http.Request) http.Handler {
	templstackH := %s.RouteNotFound(templstackNotFound)
`, reqName, e.support)
	if cases := e.missingCases(); len(cases) > 0 {
		fmt.Fprintf(b, "\ttemplstackS := templstackSegments(%s)\n\tswitch {\n", reqName)
		for _, c := range cases {
			start, end := e.behind(c.d)
			fmt.Fprintf(b, "\tcase %s:\n\t\treturn %stemplstackH%s\n", c.condition(), start, end)
		}
		b.WriteString("\t}\n")
	}
	start, end := e.behind(e.t.dirs[0])
	fmt.Fprintf(b, "\treturn %stemplstackH%s\n}\n", start, end)
	if len(e.errFuncs) == 0 && len(e.missingCases()) > 0 {
		b.WriteString(e.segmentsFunc())
	}
	b.WriteString("\n")
}
