package routes

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// tree writes templstackTree, the registration of the route tree, after the
// chains, the root package's ServiceWorker, and the attachments.
func (e *emitter) tree(routes []*route) {
	b := &e.b
	root := e.t.dirs[0]
	fmt.Fprintf(b, `// templstackTree is this route tree: its handler serves its pages, the URL
// patterns of the pages in pages.js, so that the browser runtime follows
// links to them in place (after a !, the paths of endpoints that a page
// pattern covers, which are never pages), and only the procedures, streams,
// shards, forms and expressions that belong to the tree. Registering it
// proves at start that this binary names functions by their packages'
// import paths, by which they find their tree and middleware.
var templstackTree = %[1]s.Tree(%[1]s.TreeSpec{
	Name:    %[2]s,
	Path:    %[3]s,
	Package: %[4]s,
	Pages: %[5]s,
	Imports: []string{},
%[9]s%[6]s%[7]s%[8]s})

// ServiceWorker returns next, this tree's Handler(), with a service worker:
// ui.ServiceWorker for this tree, whose build module lists the tree's own
// files.
func ServiceWorker(next http.Handler, w %[1]s.Worker) http.Handler {
	return %[1]s.TreeWorker(templstackTree, next, w)
}

`, e.support, strconv.Quote(root.runtimePath()), strconv.Quote(root.ImportPath), strconv.Quote(root.Package), pageList(routes), e.views(routes), e.modesLine(routes), e.slashLine(), e.rootErrorPagesLine())
	if len(e.t.attaches) == 0 {
		return
	}
	b.WriteString(`// init attaches the packages of //templstack:attach: what their code, and
// that of the packages below them, creates belongs to this tree and is
// served behind the middleware of the directory that attaches them.
func init() {
`)
	for _, a := range e.t.attaches {
		fmt.Fprintf(b, "\t%s.Attach(templstackTree, %s, %s)\n", e.support, e.attachedChain(a), strconv.Quote(a.path))
	}
	b.WriteString("}\n\n")
}

// Page is one page of a route tree, as templstack generate -explain lists
// it beside the page check's verdict.
type Page struct {
	// Pattern is the page's ServeMux path, with its optional or rest
	// parameter when it has one: /posts/{id}.
	Pattern string
	// Component is the page's function, qualified by its package's import
	// path: example.com/app/posts.Index.
	Component string
	// Mode is the page's mode, a word of its //templstack:page:
	// "ssr=false", "csr=false", or "" for the default, SSR and CSR.
	Mode string
	// Server is set for a page that //templstack:server keeps on the
	// server, in its doc comment or above its package clause; Reason is
	// the words after that mark, the page's own first.
	Server bool
	Reason string
	// File, Line and Col are the place of the name of the page's function,
	// as Config.Fset gives it: in a templ page, the template's.
	File      string
	Line, Col int
}

// Pages returns the pages of the tree, sorted by pattern.
func (o *Output) Pages() []Page {
	var out []Page
	for _, r := range o.routes {
		if r.page.kind != pageKind {
			continue
		}
		at := o.tree.config.Fset.Position(r.page.pos)
		reason := r.page.reason
		if !r.page.server {
			reason = r.page.dir.serverReason
		}
		out = append(out, Page{
			Pattern:   muxPath(r.path(r.tail != nil)),
			Component: r.page.dir.ImportPath + "." + r.page.name,
			Mode:      r.page.mode,
			Server:    r.page.server || r.page.dir.server,
			Reason:    reason,
			File:      at.Filename,
			Line:      at.Line,
			Col:       at.Column,
		})
	}
	slices.SortFunc(out, func(a, b Page) int { return strings.Compare(a.Pattern, b.Pattern) })
	return out
}

// Chain is a function the tree renders inside its layouts, in a render
// of its own: a page, or an error page, which renders in place of a page.
// Each is named by its package's import path: example.com/app/posts.Index.
type Chain struct {
	Component string
	Layouts   []string // outermost first
}

// Chains returns the tree's pages and error pages, each with its layouts.
func (o *Output) Chains() []Chain {
	chain := func(f *fn, layouts []*fn) Chain {
		c := Chain{Component: f.dir.ImportPath + "." + f.name}
		for _, l := range layouts {
			c.Layouts = append(c.Layouts, l.dir.ImportPath+"."+l.name)
		}
		return c
	}
	var out []Chain
	for _, r := range o.routes {
		if r.page.kind == pageKind {
			out = append(out, chain(r.page, r.layouts))
		}
	}
	for _, d := range o.tree.dirs {
		if d.errorPage != nil {
			out = append(out, chain(d.errorPage, o.tree.layouts(d)))
		}
	}
	return out
}

// views returns the line of TreeSpec.Views when Config.Views asks for it:
// the pattern of each route of a page (both of a page with an optional or
// rest parameter, with its tail and without) and its component, whose view
// the generated template files register (templgen's page check); "" for a
// tree without pages.
func (e *emitter) views(routes []*route) string {
	var lines []string
	for _, r := range routes {
		if r.page.kind != pageKind || !e.t.config.Views {
			continue
		}
		for _, withTail := range r.variants() {
			lines = append(lines, "\t\t"+strconv.Quote(muxPath(r.path(withTail)))+": "+strconv.Quote(r.page.dir.ImportPath+"."+r.page.name)+",\n")
		}
	}
	slices.Sort(lines)
	if len(lines) == 0 {
		return ""
	}
	return "\tViews: map[string]string{\n" + strings.Join(lines, "") + "\t},\n"
}

// slashLine returns the line of TreeSpec.Slash for a tree in slash mode,
// whose views the browser never renders, and "" for any other.
func (e *emitter) slashLine() string {
	if !e.t.slashMode() {
		return ""
	}
	return "\tSlash: true,\n"
}

// quoteAll returns the strings quoted, separated by commas.
func quoteAll(list []string) string {
	quoted := make([]string, len(list))
	for i, s := range list {
		quoted[i] = strconv.Quote(s)
	}
	return strings.Join(quoted, ", ")
}
