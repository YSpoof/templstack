package routes

import (
	"fmt"
	"strconv"
	"strings"
)

// tree writes templstackTree, the registration of the route tree, after the
// chains, the root package's ServiceWorker, and the attachments.
func (e *emitter) tree(routes []*route) {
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
	Pages:   []string{%[5]s},
	Imports: []string{},
})

// ServiceWorker returns next, this tree's Handler(), with a service worker:
// ui.ServiceWorker for this tree, whose build module lists the tree's own
// files.
func ServiceWorker(next http.Handler, w %[1]s.Worker) http.Handler {
	return %[1]s.TreeWorker(templstackTree, next, w)
}

`, e.support, strconv.Quote(name), strconv.Quote(root.ImportPath), strconv.Quote(root.Package), pageList(routes))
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

// quoteAll returns the strings quoted, separated by commas.
func quoteAll(list []string) string {
	quoted := make([]string, len(list))
	for i, s := range list {
		quoted[i] = strconv.Quote(s)
	}
	return strings.Join(quoted, ", ")
}
