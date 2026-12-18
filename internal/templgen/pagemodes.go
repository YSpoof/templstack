package templgen

import (
	"fmt"
	"go/ast"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// Page modes (design-pages-islands.md 5): words of //templstack:page after
// its layout word. ssr=false: the browser renders the first load too, so
// the page needs a view that navigates; a page that has none is an error
// naming why. csr=false: the page loads no runtime, so it has no view and
// may not use what only the runtime makes work (nojs.go). The routes
// generator parses and checks the words (internal/routes modes.go); the
// page check reads them here.

// The page modes.
const (
	modeSSROff = "ssr=false"
	modeCSROff = "csr=false"
)

// The messages of the page modes.
const (
	// StopNoRuntime is the verdict's stop of a csr=false page, which has no
	// view: nothing renders it in the browser.
	StopNoRuntime   = "csr=false: the page loads no runtime"
	ssrNoView       = "ssr=false page: the browser renders its first load, but it has no view: it %s; make it renderable in the browser or remove ssr=false"
	ssrNoNavigation = "ssr=false page: the browser renders its first load, but its view navigates through the server: it %s; make its reads known before rendering or remove ssr=false"
	pageDocument    = "pages do not write the document: the root layout or the framework's default document writes it; remove <!DOCTYPE>, <html>, <head> and <body> and set the title with ui.Head"
)

// pageWords returns the words after //templstack:page in g.
func pageWords(g *ast.CommentGroup) []string {
	if g == nil {
		return nil
	}
	var words []string
	for _, c := range g.List {
		if rest, ok := strings.CutPrefix(c.Text, "//templstack:page"); ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
			words = append(words, strings.Fields(rest)...)
		}
	}
	return words
}

// pageMode returns the mode word of the page directive in g, or "".
func pageMode(g *ast.CommentGroup) string {
	for _, w := range pageWords(g) {
		if w == modeSSROff || w == modeCSROff {
			return w
		}
	}
	return ""
}

// pageDocumentErrors reports, as errors, each doctype and each html, head
// and body element of the page template h, each call of ui.Styles and
// ui.Scripts, and each call of a component that writes one of them
// (pagedocs.go).
func (r *rewriter) pageDocumentErrors(h *parser.HTMLTemplate) {
	bare := false
	if fd := r.templateDecl(h); fd != nil {
		bare = pageBare(fd.Doc)
	}
	var walk func(nodes []parser.Node)
	walk = func(nodes []parser.Node) {
		for _, n := range nodes {
			switch n := n.(type) {
			case *parser.DocType:
				r.errs = append(r.errs, r.templateError(n.Range.From, pageDocument+bareText(bare)))
				continue
			case *parser.Element:
				switch strings.ToLower(n.Name) {
				case "html", "head", "body":
					r.errs = append(r.errs, r.templateError(n.Range.From, pageDocument+bareText(bare)))
					continue
				}
			case *parser.TemplElementExpression:
				r.documentCallErrors(n, bare)
			}
			forBodies(n, nil, func(nodes []parser.Node, _ parser.Node, _ bool) { walk(nodes) })
		}
	}
	walk(h.Children)
}

// templateError returns the error msg at at, a position in the template.
func (r *rewriter) templateError(at parser.Position, msg string) Error {
	return Error{File: r.f.templPath, Line: int(at.Line) + 1, Column: int(at.Col) + 1, Msg: msg}
}

// ssrChecks reports, as an error, an ssr=false page of the template h whose
// verdict v gives it no view that navigates: the browser could not render
// its first load. //templstack:server with ssr=false is the routes
// generator's error.
func (r *rewriter) ssrChecks(h *parser.HTMLTemplate, mode string, v Verdict) {
	switch {
	case mode != modeSSROff || v.Stop == StopServer:
	case v.Stop != "":
		r.errs = append(r.errs, r.templateError(h.Range.From, fmt.Sprintf(ssrNoView, v.Stop)))
	case v.Navigation != "":
		r.errs = append(r.errs, r.templateError(h.Range.From, fmt.Sprintf(ssrNoNavigation, v.Navigation)))
	}
}
