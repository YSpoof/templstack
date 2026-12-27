package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// Page views: a page has a view when it is a templ component marked
// //templstack:page (every page has a page region, inside its layouts or
// the framework's default document), whose parameters are string, int,
// []string or *string (optional: null when the address leaves it out),
// that carries no //templstack:server (on itself or above its
// package clause), and whose body and the components of the module it calls
// follow the rules of a block (docs/structure.md, "What a body may hold")
// with the additions the construct table marks page (blockConstructs):
// state declared at page level, blocks of its own, handles (resources,
// procedures, streams, forms, shards), URL state, storage, islands and
// ui.Head. Everything it renders is then a function of its parameters,
// constants, state initials and resource results. Any other page is
// rendered by the server only; templstack generate -explain says why.
//
// The generator judges the template (pageChecks): the directive, the
// parameters, then the block builder in page mode (pageview.go), whose
// first construct it cannot write is the stop. The route tree's part, the
// region and a page written in Go, is joined by the command.

// serverDirective keeps a page, or every page of a package when it stands
// above the package clause, rendered by the server only.
const serverDirective = "templstack:server"

// The stops of a page that blocks do not have, as -explain writes them
// after "server: ".
const (
	StopServer       = "//" + serverDirective
	StopGoFunction   = "a page function written in Go: write it as a templ page, or mark it //templstack:server"
	stopParamText    = "parameter %s has type %s, whose UnmarshalText runs only on the server"
	stopParamPointer = "parameter %s is optional (%s): a view's optional parameter has type *string"
	stopParamType    = "parameter %s has type %s; a view takes string, int, []string or *string"
	stopPageLocal    = "reads %s, which the view has no value for"
	stopPackageVar   = "reads %s, a package variable: the browser has no value for it; use a constant, a parameter or a resource"
	stopHandle       = "uses %s, a %s, which a page view cannot hold yet"
	stopFloatPage    = "multiplies floating-point values: a page's view does not change the Go of the page"
	stopDefect       = "the view builder failed here (a defect: please report): %v"
)

// Verdict is the page check's judgement of one page template.
type Verdict struct {
	// Component is the page's function, qualified by its package's import
	// path: example.com/app/posts.Index.
	Component string
	// Stop is what keeps the page rendered by the server only, as -explain
	// writes it after "server: ", with its place, or "" for a page with a
	// view.
	Stop string
	// Notes are, for a page with a view, the resource reads its view
	// evaluates itself, each "R (at FILE:L:C)": on a navigation the
	// browser renders, the whole result of each reaches the browser.
	Notes []string
	// Navigation is, for a page with a view, why it navigates through the
	// server, as -explain writes it after "server navigation: ", with its
	// place; "" for a page whose view navigates in the browser, the reads
	// of its first render known before rendering (pagereads.go).
	Navigation string
	// Reason is, for a page marked //templstack:server (Stop is
	// StopServer), the words after the mark: the page's own, else its
	// package's.
	Reason string
	// File, Line and Col are the place of the page's template: the
	// template's absolute path and its templ line, 1-based.
	File      string
	Line, Col int
}

// pageChecks returns the verdict of every page template of the file, whose
// package has the import path pkgPath, and the views of those that have
// one. It runs after the blocks are built: a block in a page is written by
// reference.
func (r *rewriter) pageChecks(pkgPath string) (verdicts []Verdict, views []pageView) {
	for _, n := range r.f.t.Nodes {
		h, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		fd := r.templateDecl(h)
		if fd != nil && hasDirective(fd.Doc, "templstack:error") {
			// An error page is placed inside the document as a page is.
			r.pageDocumentErrors(h)
		}
		if fd == nil || !hasDirective(fd.Doc, "templstack:page") {
			continue
		}
		v := Verdict{Component: pkgPath + "." + fd.Name.Name, File: r.f.templPath, Line: int(h.Range.From.Line) + 1, Col: int(h.Range.From.Col) + 1}
		r.pageDocumentErrors(h)
		mode := pageMode(fd.Doc)
		if mode == modeCSROff {
			// Whatever marks the page: outside a route tree no check of
			// the page modes refuses a mark beside csr=false.
			r.noRuntimeChecks(fd)
		}
		if reason, ok := r.serverMark(fd); ok {
			v.Stop, v.Reason = StopServer, reason
		} else if mode == modeCSROff {
			v.Stop = StopNoRuntime
		} else if view, stop := r.pageView(h, fd, v.Component); stop != nil {
			v.Stop = stop.what + " (at " + stop.where + ")"
		} else {
			v.Notes, v.Navigation = view.notes, view.navigation
			views = append(views, view)
		}
		r.ssrChecks(h, mode, v)
		verdicts = append(verdicts, v)
	}
	return verdicts, views
}

// buildPage runs the page builder bb over h; a variable so that a test can
// stand in for a defect of the builder.
var buildPage func(bb *blockBuilder, h *parser.HTMLTemplate) *blockStop

// init sets buildPage, which a package initializer may not: the builder
// generates packages of other components (foreign.go), which build pages.
func init() { buildPage = (*blockBuilder).build }

// pageView returns the view, named key, of the page template h, whose
// function is fd, or what keeps the page from having one. The builder runs
// on every page at every generate: a panic of it (allow, a construct only
// pages reach) stops the page, named as a defect, instead of the command.
func (r *rewriter) pageView(h *parser.HTMLTemplate, fd *ast.FuncDecl, key string) (view pageView, stop *blockStop) {
	defer func() {
		if p := recover(); p != nil {
			view, stop = pageView{}, &blockStop{fmt.Sprintf(stopDefect, p), r.place(h.Range.From)}
		}
	}()
	if stops := r.paramStops(fd); len(stops) > 0 {
		return pageView{}, &stops[0]
	}
	bb := r.pageBuilder(h, fd)
	if stop := buildPage(bb, h); stop != nil {
		return pageView{}, stop
	}
	source, args := bb.view()
	maps.Copy(r.fileUses, bb.uses)
	maps.Copy(r.fileUses, bb.forms)
	reads, navigation := bb.pageReads(fd)
	return pageView{key: key, source: source, args: args, fd: fd, notes: *bb.notes, reads: reads, navigation: navigation, lifted: bb.lifted}, nil
}

// paramsOf returns the names of the parameters of the function fd, in
// order.
func paramsOf(fd *ast.FuncDecl) []*ast.Ident {
	var ids []*ast.Ident
	for _, field := range fd.Type.Params.List {
		ids = append(ids, field.Names...)
	}
	return ids
}

// paramStops returns the stops of the parameters of the page function fd,
// in order.
func (r *rewriter) paramStops(fd *ast.FuncDecl) []blockStop {
	var stops []blockStop
	for _, id := range paramsOf(fd) {
		if what := r.paramStop(id.Name, r.pkg.Info.Defs[id].Type()); what != "" {
			stops = append(stops, blockStop{what, r.where(id.Pos())})
		}
	}
	return stops
}

// paramStop returns the stop of the page parameter name of type t, or "".
func (r *rewriter) paramStop(name string, t types.Type) string {
	text := types.TypeString(t, r.qualifier)
	switch {
	case types.Identical(t, types.Typ[types.String]), types.Identical(t, types.Typ[types.Int]),
		types.Identical(t, types.NewSlice(types.Typ[types.String])), isOptionalString(t):
		return ""
	case types.NewMethodSet(types.NewPointer(elemOf(t))).Lookup(nil, "UnmarshalText") != nil:
		return fmt.Sprintf(stopParamText, name, text)
	case isPointer(t):
		return fmt.Sprintf(stopParamPointer, name, text)
	}
	return fmt.Sprintf(stopParamType, name, text)
}

// qualifier writes a type of another package than the file's by its
// package's name, as the template does: ui.Form[Signup].
func (r *rewriter) qualifier(p *types.Package) string {
	if p == r.pkg.Types {
		return ""
	}
	return p.Name()
}

// isOptionalString reports *string, an optional parameter a view takes.
func isOptionalString(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewPointer(types.Typ[types.String]))
}

// elemOf returns the type a pointer type t points to, or t.
func elemOf(t types.Type) types.Type {
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

func isPointer(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.Pointer)
	return ok
}

// templateDecl returns the Go function templ wrote for the template h, or
// nil.
func (r *rewriter) templateDecl(h *parser.HTMLTemplate) *ast.FuncDecl {
	return r.declNamed(templateName(h))
}

// declNamed returns the function, not a method, that the file's Go
// declares as name, or nil.
func (r *rewriter) declNamed(name string) *ast.FuncDecl {
	return findFunc([]*ast.File{r.ast}, name)
}

// serverMark reports whether //templstack:server keeps the page of fd on
// the server, in its doc comment or above its package clause, and returns
// the words after that mark, the page's own first.
func (r *rewriter) serverMark(fd *ast.FuncDecl) (reason string, ok bool) {
	reason, c := directive(fd.Doc, serverDirective)
	if c == nil {
		reason, c = r.packageMark()
	}
	return reason, c != nil
}

// packageMark returns the first //templstack:server above the package
// clause of a file of the package, or nil, and the words after it.
func (r *rewriter) packageMark() (reason string, mark *ast.Comment) {
	for _, f := range r.pkg.Files {
		if reason, c := fileServerMark(f); c != nil {
			return reason, c
		}
	}
	return "", nil
}

// fileServerMark returns the first //templstack:server above the package
// clause of f, or nil, and the words after it.
func fileServerMark(f *ast.File) (reason string, mark *ast.Comment) {
	for _, g := range f.Comments {
		if reason, c := directive(g, serverDirective); c != nil && g.Pos() < f.Package {
			return reason, c
		}
	}
	return "", nil
}

// hasDirective reports whether the comment group g holds the line comment
// //name, with or without words after it.
func hasDirective(g *ast.CommentGroup, name string) bool {
	_, c := directive(g, name)
	return c != nil
}

// directive returns the first line comment //name of the comment group g,
// or nil, and the words after it, as written.
func directive(g *ast.CommentGroup, name string) (words string, c *ast.Comment) {
	if g == nil {
		return "", nil
	}
	for _, c := range g.List {
		if rest, ok := directiveRest(c.Text, name); ok {
			return strings.TrimSpace(rest), c
		}
	}
	return "", nil
}

// directiveRest returns what follows //name in text, a line comment, and
// whether text is that directive, as the route tree reads one
// (internal/routes parseDirective), so that the two never disagree on a
// page or on a mark that keeps one on the server: name is templstack:WORD,
// and the directive //templstack:WORD, alone or with words after it. White
// space after the colon makes it none, which misspelledMark reports.
func directiveRest(text, name string) (rest string, ok bool) {
	space, word, _ := strings.Cut(name, ":")
	text, ok = strings.CutPrefix(text, "//"+space+":")
	if fields := strings.Fields(text); !ok || len(fields) == 0 || fields[0] != word || strings.TrimLeft(text, " \t") != text {
		return "", false
	}
	return strings.TrimPrefix(strings.TrimSpace(text), word), true
}
