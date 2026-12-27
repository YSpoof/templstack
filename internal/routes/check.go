package routes

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// route is one page or handler with its URL.
type route struct {
	page *fn // the page or the handler
	// segments of the URL path without the tail; a parameter is written
	// {name}.
	segments []string
	// params are the path parameters of segments, in URL order.
	params []routeParam
	// tail is the page's optional or rest parameter, which follows segments
	// in the URL when it is given, or nil.
	tail *routeParam
	// layouts wrap the page, outermost first.
	layouts []*fn
}

type routeParam struct {
	param
	used bool // a function of the route takes it
}

// variants lists the forms of the route's URL: without the tail, and, for
// a route with a tail, with it.
func (r *route) variants() []bool {
	if r.tail == nil {
		return []bool{false}
	}
	return []bool{false, true}
}

// path returns the segments of the URL, with the tail or without.
func (r *route) path(withTail bool) []string {
	if !withTail {
		return r.segments
	}
	tail := "{" + r.tail.name + "}"
	if r.tail.rest {
		tail = "{" + r.tail.name + "...}"
	}
	return append(slices.Clip(r.segments), tail)
}

// methods are the methods the route's patterns name: GET for a page, which
// answers HEAD too; for a handler those it lists, or none for every method.
func (r *route) methods() []string {
	if r.page.kind == handlerKind {
		return r.page.methods
	}
	return []string{"GET"}
}

// patterns are the route's http.ServeMux patterns, with the tail or
// without: one per method, or one without a method.
func (r *route) patterns(withTail bool) []string {
	path := muxPath(r.path(withTail))
	if len(r.methods()) == 0 {
		return []string{path}
	}
	var out []string
	for _, m := range r.methods() {
		out = append(out, m+" "+path)
	}
	return out
}

// muxPath writes segments as the path of an http.ServeMux pattern.
func muxPath(segments []string) string {
	if len(segments) == 0 {
		return "/{$}" // the root page only, not every path
	}
	return "/" + strings.Join(segments, "/")
}

// pagePatterns are the route's patterns for the browser runtime's list of
// pages: the URL's segments, each parameter written {}, whatever its type;
// an optional parameter gives the URL with and without it, and a rest
// parameter one pattern ending in {...}, which stands for the URL without
// it and every URL below. Handlers have none: links to them load as
// documents.
func (r *route) pagePatterns() []string {
	if r.page.kind == handlerKind {
		return nil
	}
	var out []string
	for _, withTail := range r.variants() {
		if r.tail != nil && r.tail.rest && !withTail {
			continue // the pattern with {...} stands for it
		}
		out = append(out, pageForm(r.path(withTail)))
	}
	return out
}

// pageForm writes a path in the page list's syntax: each parameter {},
// a rest parameter {...}.
func pageForm(path []string) string {
	var segments []string
	for _, s := range path {
		switch {
		case isMulti(s):
			s = "{...}"
		case isParam(s):
			s = "{}"
		}
		segments = append(segments, s)
	}
	return "/" + strings.Join(segments, "/")
}

// notPages returns the page list's entries for the paths of handlers that a
// page pattern covers, each written ! and a pattern: the browser would take
// such a path for a page, fetch it in place, find no page there and load it
// again as a document, running the handler twice. Only handlers that answer
// GET count, as a link is a GET; for a path both match where the handler is
// more specific, the handler serves it.
func notPages(routes []*route) []string {
	var out []string
	for _, h := range routes {
		if h.page.kind != handlerKind || !answersGet(h) {
			continue
		}
		for _, hv := range h.variants() {
			if segments := h.path(hv); pageCovers(routes, segments) {
				out = append(out, "!"+pageForm(segments))
			}
		}
	}
	return out
}

// pageCovers reports whether a pattern of a page among routes matches every
// path that the pattern of segments matches.
func pageCovers(routes []*route, segments []string) bool {
	for _, p := range routes {
		if p.page.kind != pageKind {
			continue
		}
		for _, pv := range p.variants() {
			if rel := comparePaths(segments, p.path(pv)); rel == moreSpecific || rel == equivalent {
				return true
			}
		}
	}
	return false
}

// check gives every page its URL and checks parameters and conflicts.
func (t *tree) check() []*route {
	for _, d := range t.dirs {
		t.checkDir(d)
		t.checkPublicCode(d)
	}
	var routes []*route
	for _, page := range t.pages {
		t.checkMode(page)
		if r := t.route(page); r != nil && !t.conflicts(r, routes) {
			routes = append(routes, r)
		}
	}
	slices.SortFunc(routes, func(a, b *route) int {
		return cmp.Or(strings.Compare(muxPath(a.segments), muxPath(b.segments)), cmp.Compare(a.page.kind, b.page.kind))
	})
	t.cycles(routes)
	t.sharedURLs()
	return routes
}

// checkPublicCode refuses a middleware marked publiccode below one that
// guards code: the guard above keeps the code of the packages below it, so
// the word would either mislead its author or weaken that guard.
func (t *tree) checkPublicCode(d *dir) {
	if d.middleware == nil || d.middleware.word != publicCode {
		return
	}
	for up := d.parent; up != nil; up = up.parent {
		if m := up.middleware; m != nil && m.word != publicCode {
			t.errorAt(d.middleware.pos, d.middleware.describe()+" is marked publiccode below "+m.describe()+" at "+m.where+", which guards the code of every package below it: "+
				"code a guard keeps cannot be made public below it; drop publiccode, or put the public code in a package outside the middleware of "+t.dirName(up))
			return
		}
	}
}

// sharedURLs reports two directories that are not groups and have the same
// URL, through a group, parameters of other names or names that differ in
// '_' and '-', but other error pages or other middleware for the paths
// below it: which one an unknown path reaches would depend on the
// directories' names, and an unknown path below a guarded directory could
// be answered outside its guard.
func (t *tree) sharedURLs() {
	seen := map[string]*dir{}
	for _, d := range t.dirs[1:] {
		if d.group || len(d.Files) == 0 {
			continue
		}
		segments, _ := t.dirURL(d.Rel)
		url := pageForm(segments)
		other := seen[url]
		if other == nil {
			seen[url] = d
			continue
		}
		if !slices.Equal(errorChain(d), errorChain(other)) {
			t.errorAt(d.Files[0].Syntax.Package, "directory "+d.Rel+" has the URL "+url+", as directory "+other.Rel+" has, but other error pages serve the paths below it, "+
				"so which one an unknown path below "+url+" gets would depend on the directories' names: put the error page in a directory above both, or give one of them another URL")
		}
		if !slices.Equal(middlewareOf(d), middlewareOf(other)) {
			t.errorAt(d.Files[0].Syntax.Package, "directory "+d.Rel+" has the URL "+url+", as directory "+other.Rel+" has, but other middleware serves it, "+
				"so which one runs for an unknown path below "+url+" would depend on the directories' names: put the middleware in a directory above both, or give one of them another URL")
		}
	}
}

// cycles reports an import of the root package in a package the handler
// calls into: the generated file imports that package from the root, so
// the two would import each other. A package imported only for its chain
// is left out instead (importable).
func (t *tree) cycles(routes []*route) {
	used := t.used(routes)
	root := t.dirs[0]
	for _, d := range t.dirs[1:] {
		if !used[d] {
			continue
		}
		for _, f := range d.Files {
			for _, spec := range f.Syntax.Imports {
				if p, _ := strconv.Unquote(spec.Path.Value); p == root.ImportPath {
					t.errorAt(spec.Pos(), "package "+d.Rel+" imports the root package "+p+", but the root package imports every route package for its handler, "+
						"so the two would import each other: put shared components in a package outside the root")
				}
			}
		}
	}
}

// used returns the directories whose packages the handler calls into: those
// of the pages, the error pages, the layouts around them, and the
// middleware.
func (t *tree) used(routes []*route) map[*dir]bool {
	used := map[*dir]bool{}
	mark := func(fns ...*fn) {
		for _, f := range fns {
			used[f.dir] = true
		}
	}
	for _, r := range routes {
		mark(r.page)
		mark(r.layouts...)
	}
	for _, d := range t.dirs {
		if d.errorPage != nil {
			mark(d.errorPage)
			mark(t.layouts(d)...)
		}
	}
	for _, d := range t.dirs {
		if d.middleware != nil {
			mark(d.middleware)
		}
	}
	return used
}

// declared returns the parameters declared by d and the directories above
// it, by name.
func declared(d *dir) map[string]*param {
	params := map[string]*param{}
	for ; d != nil; d = d.parent {
		if d.param != nil {
			params[d.param.name] = d.param
		}
	}
	return params
}

// checkDir checks the parameter declared by d against those above it, and
// the parameters of d's layout.
func (t *tree) checkDir(d *dir) {
	if d.group && d.param != nil {
		t.errorAt(d.param.pos, "directory "+d.Rel+" is a group, which adds no URL segment, so it cannot be a parameter: move the parameter into a directory below it")
		d.param = nil
	}
	if d.param != nil && d.parent != nil {
		if above := declared(d.parent)[d.param.name]; above != nil {
			t.errorAt(d.param.pos, "parameter "+d.param.name+" is already declared above, at "+above.where+": the names of one path must differ")
			d.param = nil
		}
	}
	if d.layout == nil {
		return
	}
	params := declared(d)
	for _, p := range d.layout.params {
		decl := params[p.name]
		if decl == nil {
			t.errorAt(p.pos, "parameter "+p.name+" of "+d.layout.describe()+" is declared by no directory at or above "+t.dirName(d)+" (//templstack:param)")
			d.layout = nil
			return
		}
		if !t.sameType(p, decl, d.layout) {
			d.layout = nil
			return
		}
	}
}

func (t *tree) sameType(p param, decl *param, f *fn) bool {
	if !p.sameTypeAs(*decl) {
		t.errorAt(p.pos, "parameter "+p.name+" of "+f.describe()+" has type "+p.typ+", but is declared "+decl.typ+" at "+decl.where)
		return false
	}
	return true
}

func (t *tree) dirName(d *dir) string {
	if d.Rel == "" {
		return "the root"
	}
	return d.Rel
}

// dirURL returns the segments of the URL of the directory at rel and its
// parameters, in URL order. Segments come from the directory's own path, so
// a directory left out of the tree still gives its segment; the directories
// that were given add their parameters.
func (t *tree) dirURL(rel string) (segments []string, params []routeParam) {
	if rel == "" {
		return nil, nil
	}
	prefix := ""
	for _, elem := range strings.Split(rel, "/") {
		prefix = path.Join(prefix, elem)
		d := t.byRel[prefix]
		switch {
		case d != nil && d.group:
			// A group adds no segment.
		case d != nil && d.param != nil:
			segments = append(segments, "{"+d.param.name+"}")
			params = append(params, routeParam{param: *d.param})
		default:
			segments = append(segments, segment(elem))
		}
	}
	return segments, params
}

// layouts returns the layouts that wrap what d holds, outermost first. A
// layout marked root has the root layout alone above it, one marked bare
// none.
func (t *tree) layouts(d *dir) []*fn {
	var out []*fn
	for ; d != nil; d = d.parent {
		l := d.layout
		if l == nil {
			continue
		}
		out = append(out, l)
		if l.word == "root" {
			out = append(out, t.layouts(t.dirs[0])...)
		}
		if l.word != "" {
			break
		}
	}
	slices.Reverse(out)
	return out
}

// errorChain returns the directories whose error pages serve d, nearest
// first: d's own and those above it.
func errorChain(d *dir) []*dir {
	var out []*dir
	for ; d != nil; d = d.parent {
		if d.errorPage != nil {
			out = append(out, d)
		}
	}
	return out
}

// route returns the URL and parameters of page, or nil after an error.
func (t *tree) route(page *fn) *route {
	r := &route{page: page}
	r.segments, r.params = t.dirURL(page.dir.Rel)
	switch {
	case page.kind == handlerKind:
	case page.word == "root":
		r.layouts = t.layouts(t.dirs[0])
	case page.word == "bare":
	default:
		r.layouts = t.layouts(page.dir)
	}

	params := declared(page.dir)
	own := page.params
	if n := len(own); n > 0 && (own[n-1].rest || own[n-1].optional) {
		tail := own[n-1]
		own = own[:n-1]
		if decl := params[tail.name]; decl != nil {
			t.errorAt(tail.pos, "parameter "+tail.name+" of "+page.describe()+" is "+tail.written()+", but is declared at "+decl.where+
				": a directory parameter is always present; write "+tail.name+" "+decl.typ)
			return nil
		}
		r.tail = &routeParam{param: tail, used: true}
	}
	var rest []param
	for _, p := range own {
		decl := params[p.name]
		switch {
		case decl == nil:
			rest = append(rest, p)
		case !t.sameType(p, decl, page):
			return nil
		}
	}
	// The file's own segment is its name without its last extension, .go
	// or .templ: todos.json.go serves /todos.json.
	stem := strings.TrimSuffix(page.file, path.Ext(page.file))
	index := stem == "index" || stem == "app"
	switch {
	case len(rest) > 1:
		names := make([]string, len(rest))
		for i, p := range rest {
			names[i] = p.name
		}
		t.errorAt(page.pos, page.describe()+" has parameters "+strings.Join(names, ", ")+" that no directory declares; only one may stand for the file's segment")
		return nil
	case len(rest) == 1 && index:
		t.errorAt(page.pos, page.describe()+" has parameter "+rest[0].name+" that no directory declares; "+page.file+" is the page of its directory, which has no segment of its own for it")
		return nil
	case len(rest) == 1:
		r.segments = append(r.segments, "{"+rest[0].name+"}")
		r.params = append(r.params, routeParam{param: rest[0]})
	case !index:
		r.segments = append(r.segments, segment(stem))
	}

	// The parameters' segments come in the order of r.params; every other
	// segment is a name, which may not pass for a parameter by its braces.
	next := 0
	for _, s := range r.segments {
		if next < len(r.params) && s == "{"+r.params[next].name+"}" {
			next++
			continue
		}
		if !validSegment(s) {
			t.errorAt(page.pos, "the URL of "+page.describe()+" would hold the segment "+s+": "+segmentNames)
			return nil
		}
	}
	// The whole name is checked too, also when a parameter stands for the
	// file's segment and for what follows the last dot: the links file
	// writes it in a comment, where a line break would end the comment.
	if !validSegment(segment(page.file)) {
		t.errorAt(page.pos, "file "+strconv.Quote(page.file)+" of "+page.describe()+": "+segmentNames)
		return nil
	}
	for i := range r.params {
		r.params[i].used = takes(page, r.params[i].name) || takenBy(r.layouts, r.params[i].name)
	}
	return r
}

// segment turns a file or directory name into a URL segment.
func segment(name string) string { return strings.ReplaceAll(name, "_", "-") }

func validSegment(s string) bool {
	return s != "" && s != "." && s != ".." && strings.IndexFunc(s, func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsDigit(c) && !strings.ContainsRune("-.~", c)
	}) < 0
}

// segmentNames says what validSegment takes, for messages.
const segmentNames = "file and directory names in a route tree may use letters, digits, '-', '_', '.' and '~'"

func takes(f *fn, name string) bool {
	return slices.ContainsFunc(f.params, func(p param) bool { return p.name == name })
}
