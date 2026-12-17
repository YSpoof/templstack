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
	e.t.routes = routes
	b := &e.b
	root := e.t.dirs[0]
	name := root.ImportPath
	if root.Package == "main" {
		name = "main" // the name its functions carry at run time
	}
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
%[6]s%[7]s})

// ServiceWorker returns next, this tree's Handler(), with a service worker:
// ui.ServiceWorker for this tree, whose build module lists the tree's own
// files.
func ServiceWorker(next http.Handler, w %[1]s.Worker) http.Handler {
	return %[1]s.TreeWorker(templstackTree, next, w)
}

`, e.support, strconv.Quote(name), strconv.Quote(root.ImportPath), strconv.Quote(root.Package), pageList(routes), e.views(), e.slashLine())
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
	// Region reports that the page renders inside layouts, in a page
	// region.
	Region bool
}

// Pages returns the pages of the tree, sorted by pattern.
func (o *Output) Pages() []Page { return pages(o.tree.routes) }

// pages returns the pages of routes, sorted by pattern.
func pages(routes []*route) []Page {
	var out []Page
	for _, r := range routes {
		if r.page.kind != pageKind {
			continue
		}
		out = append(out, Page{
			Pattern:   muxPath(r.path(r.tail != nil)),
			Component: r.page.dir.ImportPath + "." + r.page.name,
			Region:    len(r.layouts) > 0,
		})
	}
	slices.SortFunc(out, func(a, b Page) int { return strings.Compare(a.Pattern, b.Pattern) })
	return out
}

// views returns the line of TreeSpec.Views when Config.Views asks for it:
// the pattern of each route of a page with a page region (both of a page
// with an optional or rest parameter, with its tail and without) and its
// component, whose view the generated template files register (templgen's
// page check); "" for a tree without such a page.
func (e *emitter) views() string {
	var lines []string
	for _, r := range e.t.routes {
		if r.page.kind != pageKind || len(r.layouts) == 0 || !e.t.config.Views {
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
