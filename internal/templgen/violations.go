package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
)

// The universal rule: every page of a route tree renders alike on the
// server and in the browser, or carries //templstack:server, on itself or
// above its package clause. A page that breaks it is a Violation, which
// templstack generate reports (cmd/templstack). The rule judges pages
// only: a component or a block is judged through the pages that render
// it; a page with ssr=false or csr=false is exempt (its own checks apply),
// and so are layouts and error pages, which the server renders.
//
// With UniversalRule, the generator also warns of a mark that keeps on the
// server a page the browser renders as the server does, and of a page that
// stays on the server only through a defect of the view builder.

// The warnings of the universal rule.
const (
	warnStaleTodo        = "//templstack:server todo: on page %s is stale: the browser renders the page as the server does; remove the mark"
	warnStaleMark        = "//templstack:server on page %s keeps on the server a page the browser renders as the server does: remove the mark, or write the reason after it"
	warnStalePackageTodo = "//templstack:server todo: above package %s is stale: the browser renders its pages as the server does; remove the mark"
	warnStalePackage     = "//templstack:server above package %s keeps on the server pages the browser renders as the server does: remove the mark, or write the reason after it"
	warnDefectOnly       = "%s; the page stays on the server until it is fixed"
)

// todoWord starts the reason that templstack generate -mark writes: the
// page waits for a rewrite.
const todoWord = "todo:"

// Violation is a page of a route tree that is not universal and carries no
// //templstack:server.
type Violation struct {
	// Page is the page's function, qualified by its package's import path.
	Page string
	// File, Line and Col are the place of its declaration: the line of
	// templ Name( of a template, the name of a function written in Go.
	File      string
	Line, Col int
	// Go is set for a page function written in Go, which the generator
	// cannot check.
	Go bool
	// Stops are the page's own constructs that keep the browser from
	// rendering it as the server does, in source order, a call of a
	// component that stops among them; none for a page written in Go.
	// Defects of the view builder are left out.
	Stops []Stop
}

// UniversalRule turns on, for the packages generated after it, the
// warnings of the universal rule.
func (g *Generator) UniversalRule() { g.universal = true }

// Violations returns the pages of tree that break the universal rule, in
// the order of tree.Pages. A page whose only stops are defects of the view
// builder breaks nothing: the framework is at fault (UniversalRule warns).
func (g *Generator) Violations(tree Tree) []Violation {
	var out []Violation
	for _, p := range tree.Pages {
		v, templ := g.verdicts[p.Component]
		switch {
		case p.Mode != "" || p.Server:
		case !templ:
			out = append(out, Violation{Page: p.Component, File: p.File, Line: p.Line, Col: p.Col, Go: true})
		case v.Stop == "" || v.Stop == StopServer:
		default:
			if stops := g.pageStops(v); len(stops) > 0 {
				out = append(out, Violation{Page: p.Component, File: v.File, Line: v.Line, Col: v.Col, Stops: stops})
			}
		}
	}
	return out
}

// pageStops returns the stops of the stopped page of v, in source order,
// without defects; the verdict's own stop when collecting found none but
// a defect where the builder that stops at the first construct found one.
func (g *Generator) pageStops(v Verdict) []Stop {
	stops := slices.DeleteFunc(slices.Clone(g.stops[v.Component]), isDefect)
	if len(stops) == 0 && !strings.HasPrefix(v.Stop, stopDefectPrefix) {
		stops = []Stop{verdictStop(v)}
	}
	slices.SortStableFunc(stops, func(a, b Stop) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
	})
	return stops
}

// stopDefectPrefix starts the text of a defect of the view builder.
var stopDefectPrefix, _, _ = strings.Cut(stopDefect, "%")

// isDefect reports whether s is a defect of the view builder, which the
// universal rule does not count: collecting classes it skipped.
func isDefect(s Stop) bool { return s.Class == "skipped" }

// verdictStop returns the stop of the verdict v, "WHAT (at FILE:L:C)", as
// a Stop.
func verdictStop(v Verdict) Stop {
	what, where, _ := strings.Cut(v.Stop, " (at ")
	return placed(Stop{Text: what}, filepath.Dir(v.File), strings.TrimSuffix(where, ")"))
}

// PageName returns the name messages give the page or component c,
// qualified by its package's import path: the last element of the path
// and the name, live.Inbox.
func PageName(c string) string {
	dot := strings.LastIndexByte(c, '.')
	return c[strings.LastIndexByte(c[:dot], '/')+1:]
}

// ruleWarnings returns the warnings of the universal rule over rs, the
// rewriters of one package: a stale mark on a page or above the package
// clause (stale), and a page whose stops are only defects.
func ruleWarnings(rs []*rewriter) ErrorList {
	var warns ErrorList
	underPackage, staleUnder := 0, 0
	for _, r := range rs {
		for _, v := range r.f.verdicts {
			stops := r.f.stops[v.Component]
			switch {
			case v.Stop == StopServer:
				own, mark := r.pageMark(v.Component)
				if mark == nil {
					underPackage++
					if stale(stops) {
						staleUnder++
					}
					continue
				}
				if text := staleText(own, warnStaleTodo, warnStaleMark); stale(stops) && text != "" {
					warns = append(warns, r.f.errorAt(r.pkg.Fset.Position(mark.Slash), fmt.Sprintf(text, PageName(v.Component))))
				}
			case strings.HasPrefix(v.Stop, stopDefectPrefix) && !slices.ContainsFunc(stops, func(s Stop) bool { return !isDefect(s) }):
				what, _, _ := strings.Cut(v.Stop, " (at ")
				warns = append(warns, Error{File: v.File, Line: v.Line, Column: v.Col, Msg: fmt.Sprintf(warnDefectOnly, what)})
			}
		}
	}
	if underPackage == 0 || staleUnder < underPackage || goPageUnder(rs) {
		return warns
	}
	pkg := rs[0].pkg
	reason, mark := rs[0].packageMark() // there is one: it keeps a page here
	if text := staleText(reason, warnStalePackageTodo, warnStalePackage); text != "" {
		warns = append(warns, warningAt(rs, pkg.Fset.Position(mark.Slash), fmt.Sprintf(text, pkg.Types.Name())))
	}
	return warns
}

// stale reports whether a marked page's stops are only its mark.
func stale(stops []Stop) bool {
	return !slices.ContainsFunc(stops, func(s Stop) bool { return s.Class != "server" })
}

// staleText returns the warning for a stale mark with reason: todo for the
// migration word, bare for none, "" for another reason, which is a choice.
func staleText(reason, todo, bare string) string {
	switch {
	case strings.HasPrefix(reason, todoWord):
		return todo
	case reason == "":
		return bare
	}
	return ""
}

// pageMark returns the reason and the comment of the //templstack:server
// in the doc comment of the page component of r's file, or a nil comment
// for a page its package's mark keeps on the server.
func (r *rewriter) pageMark(component string) (reason string, mark *ast.Comment) {
	if fd := r.declNamed(component[strings.LastIndexByte(component, '.')+1:]); fd != nil {
		return directive(fd.Doc, serverDirective)
	}
	return "", nil
}

// goPageUnder reports whether the package of rs has a page function
// written in Go that its package's mark keeps on the server: one without
// a mark of its own or a mode, which the generator cannot check.
func goPageUnder(rs []*rewriter) bool {
	pkg := rs[0].pkg
	for _, f := range pkg.Files {
		name := filepath.Base(pkg.Fset.Position(f.Package).Filename)
		if slices.ContainsFunc(rs, func(r *rewriter) bool { return r.f.goName == name }) {
			continue
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && hasDirective(fd.Doc, "templstack:page") &&
				!hasDirective(fd.Doc, serverDirective) && pageMode(fd.Doc) == "" {
				return true
			}
		}
	}
	return false
}

// warningAt returns a warning at p, in a template's Go moved to the
// template.
func warningAt(rs []*rewriter, p token.Position, msg string) Error {
	for _, r := range rs {
		if filepath.Base(p.Filename) == r.f.goName {
			return r.f.errorAt(p, msg)
		}
	}
	return Error{File: p.Filename, Line: p.Line, Column: p.Column, Msg: msg}
}
