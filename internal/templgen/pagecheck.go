package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// Page views: a page has a view when it is a templ component marked
// //templstack:page whose route gives it a page region (at least one
// layout, not bare), whose parameters are string, int or []string, that
// carries no //templstack:server (on itself or above its package clause),
// and whose body and the components of its file it calls follow the rules
// of a block (docs/structure.md, "What a body may hold") with three
// additions: state declared at page level, blocks of its own, and reads of
// the package's resources and procedures. Everything it renders is then a
// function of its parameters, constants, state initials and resource
// results. Any other page is rendered by the server only; templstack
// generate -explain says why.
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
	StopGoFunction   = "a page function written in Go"
	StopNoRegion     = "no page region (the page has no layout)"
	stopParamText    = "parameter %s has type %s, whose UnmarshalText runs only on the server"
	stopParamPointer = "parameter %s is optional (%s): pointers do not travel"
	stopParamType    = "parameter %s has type %s; a view takes string, int or []string"
	stopPageLocal    = "reads %s, which the view has no value for"
	stopPackageVar   = "reads %s, a package variable: the browser has no value for it; read it through a resource"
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
	// evaluates itself, each "R (at FILE:L:C)": reads the server alone
	// makes today, whose whole result a view would need when views
	// navigate.
	Notes []string
	// Navigation is, for a page with a view, why it navigates through the
	// server, as -explain writes it after "server navigation: ", with its
	// place; "" for a page whose view navigates in the browser, the reads
	// of its first render known before rendering (pagereads.go).
	Navigation string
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
		if fd == nil || !hasDirective(fd.Doc, "templstack:page") {
			continue
		}
		v := Verdict{Component: pkgPath + "." + fd.Name.Name}
		if hasDirective(fd.Doc, serverDirective) || r.serverPackage() {
			v.Stop = StopServer
		} else if view, stop := r.pageView(h, fd, v.Component); stop != nil {
			v.Stop = stop.what + " (at " + stop.where + ")"
		} else {
			v.Notes, v.Navigation = view.notes, view.navigation
			views = append(views, view)
		}
		verdicts = append(verdicts, v)
	}
	return verdicts, views
}

// buildPage runs the page builder bb over h; a variable so that a test can
// stand in for a defect of the builder.
var buildPage = func(bb *blockBuilder, h *parser.HTMLTemplate) *blockStop { return bb.build(h) }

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
	for _, field := range fd.Type.Params.List {
		for _, id := range field.Names {
			if what := r.paramStop(id.Name, r.pkg.Info.Defs[id].Type()); what != "" {
				return pageView{}, &blockStop{what, r.where(id.Pos())}
			}
		}
	}
	bb := r.pageBuilder(h, fd)
	if stop := buildPage(bb, h); stop != nil {
		return pageView{}, stop
	}
	source, args := bb.view()
	reads, navigation := bb.pageReads(fd)
	return pageView{key: key, source: source, args: args, fd: fd, notes: *bb.notes, reads: reads, navigation: navigation}, nil
}

// paramStop returns the stop of the page parameter name of type t, or "".
func (r *rewriter) paramStop(name string, t types.Type) string {
	text := types.TypeString(t, r.qualifier)
	switch {
	case types.Identical(t, types.Typ[types.String]), types.Identical(t, types.Typ[types.Int]),
		types.Identical(t, types.NewSlice(types.Typ[types.String])):
		return ""
	case isPointer(t):
		return fmt.Sprintf(stopParamPointer, name, text)
	case types.NewMethodSet(types.NewPointer(t)).Lookup(nil, "UnmarshalText") != nil:
		return fmt.Sprintf(stopParamText, name, text)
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

func isPointer(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.Pointer)
	return ok
}

// templateDecl returns the Go function templ wrote for the template h, or
// nil.
func (r *rewriter) templateDecl(h *parser.HTMLTemplate) *ast.FuncDecl {
	name := templateName(h)
	for _, d := range r.ast.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name == name {
			return f
		}
	}
	return nil
}

// serverPackage reports whether a file of the package carries
// //templstack:server above its package clause.
func (r *rewriter) serverPackage() bool {
	for _, f := range r.pkg.Files {
		for _, g := range f.Comments {
			if g.Pos() < f.Package && hasDirective(g, serverDirective) {
				return true
			}
		}
	}
	return false
}

// hasDirective reports whether the comment group g holds the line comment
// //name, with or without words after it.
func hasDirective(g *ast.CommentGroup, name string) bool {
	if g == nil {
		return false
	}
	for _, c := range g.List {
		text, ok := strings.CutPrefix(c.Text, "//"+name)
		if ok && (text == "" || text[0] == ' ' || text[0] == '\t') {
			return true
		}
	}
	return false
}
