package routes

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Generated names start with templstack, which the root package may not use, so
// they cannot meet its names. Path parameters are held in variables named
// by their position in the route, templstackP1, templstackP2, and so on; error
// pages are rendered by functions named by their directory, one per directory
// that has one (see nameOf).
const (
	reqName = "templstackR"
	okName  = "templstackOK"
)

// emitter writes the generated file.
type emitter struct {
	t       *tree
	b       bytes.Buffer
	aliases map[*dir]string
	support string // alias of the support package
	comp    string // the component type, qualified by its alias
	// errFuncs names the function that renders a directory's error page.
	errFuncs map[*dir]string
	// typeAliases names the packages of parameter types by import path; the
	// root package has none.
	typeAliases map[string]string
	// textTypes are the named parameter types, as the file refers to them.
	textTypes []string
	// chains names the variable of each directory that registers a
	// middleware chain.
	chains map[*dir]string
}

// emit writes the generated file.
func (t *tree) emit(routes []*route) *Output {
	e := &emitter{t: t, errFuncs: map[*dir]string{}}
	for _, d := range t.dirs {
		if d.errorPage != nil {
			e.errFuncs[d] = nameOf("templstackE", d.Rel)
		}
	}
	e.nameChains()
	read := e.readParams(routes)
	ints := slices.ContainsFunc(read, isInt)
	imports := e.imports(routes, read)
	b := &e.b
	b.WriteString(Header)
	fmt.Fprintf(b, "\npackage %s\n\nimport (\n", t.dirs[0].Package)
	b.WriteString("\ttemplstackctx \"context\"\n")
	if len(e.textTypes) > 0 {
		b.WriteString("\t\"encoding\"\n")
	}
	b.WriteString("\t\"net/http\"\n\t\"net/url\"\n\t\"path\"\n")
	if ints {
		b.WriteString("\t\"strconv\"\n")
	}
	b.WriteString("\t\"strings\"\n\t\"sync\"\n\n")
	for _, imp := range imports {
		fmt.Fprintf(b, "\t%s %s\n", imp.alias, strconv.Quote(imp.path))
	}
	// A path that is not in its canonical spelling is redirected to it
	// first, for every method, as the mux redirects an unclean path, so
	// every later reader (the browser files, the mux, middleware, a page)
	// sees one spelling of each literal path. The canonical spelling is the
	// normal form of RFC 3986 for each segment of the escaped path (escapes
	// upper case, escapes of unreserved characters decoded), then the path
	// cleaned as the mux cleans it: /%61bout becomes /about,
	// /posts/../%61bout too in one redirect. A reserved character raw or
	// escaped stays as written, so a link built by url.PathEscape or by
	// encodeURIComponent is served without a redirect: the mux gives a
	// parameter the same value for both, and literal segments hold no
	// reserved character (validSegment). An encoded
	// slash or dot stays data inside its segment, as the mux reads it, so
	// /files/a%2F..%2Fb and /files/%2E%2E are not redirected. A string or rest
	// parameter whose decoded value is . or .., or holds a slash, a
	// backslash or a NUL byte, names no page, so no value stands for a
	// directory or a path; a typed parameter's UnmarshalText decides. A
	// malformed escape never gets here: net/http answers it with 400. The
	// target is built from the canonical path and the raw query alone: a
	// path-absolute reference, never a copy of the request URL, which a
	// proxy-style request line gives a scheme and host. The cleaned path
	// starts with a single slash, so //host/x becomes /host/x and is never
	// read as a host. The request target *, of OPTIONS *, is no path: it
	// goes to the mux, which answers it with 400, as it does without this
	// handler.
	//
	// The spelling's 307 comes first, for every path alike, so it tells no
	// page. The form step (emit_form.go) runs on the canonical path: its
	// 308 to the other form of a page's address is answered behind the
	// page's own middleware (templstackAnswer, RouteAnswer), after the
	// checks of a page's POST, so a guard there answers a page's address
	// as one that names none. A path in another spelling and form so takes
	// two redirects. RouteRedirect answers the runtime's navigation in
	// place with the framework's redirect answer.
	//
	// The browser files are served before the mux: their pattern would have
	// no method, and beside a page pattern that starts with a parameter,
	// such as GET /{name}/posts, neither would be more specific, so the mux
	// would refuse the second. The prefix without its trailing slash goes to
	// them too, so that a root parameter page never sees the value _templstack
	// (the browser files answer it with 404). The test reads the canonical
	// path on segments, so /_templstack%2Fx, one segment, is not theirs. A
	// page URL whose first segment is _templstack elsewhere needs no care: a
	// directory of that name is never part of a route tree.
	//
	// A path that matches no page or handler under GET, or under a method a
	// handler lists, is not found, whatever the method; one that does is
	// the mux's. For a method that matches nothing there the mux's 405 is
	// answered behind the middleware of the route the lookup found, as the
	// other form's 308 is. Registering the not-found page on "/" instead
	// would match every method and path, and keep the mux from answering
	// 405.
	fmt.Fprintf(b, `)

// Handler serves every page of the route tree inside its layouts, its
// endpoints, and the framework's browser files. A page's URL answers GET and
// HEAD, POST for a form submission (its query's _form names a form), and 405
// to other methods; the other form of a page's address, with or without a
// final slash, is redirected to the tree's form with 308; every other path
// gets the error page with status 404, and a page that fails gets it with
// status 500. An endpoint that answers a method other than GET, HEAD or
// OPTIONS is behind the cross-origin protection of procedure calls: a
// browser's request from another site gets 403 (ui.TrustOrigin admits an
// origin); one marked open, as //templstack:handler POST open, is not, for
// other sites to call.
func Handler() http.Handler {
%[3]s	templstackMux := templstackRoutes()
	templstackAssets := %[1]s.Assets()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Development mode serves local names only, for every path.
		if %[1]s.RefuseDevHost(w, r) {
			return
		}
		// The request record, for cookies and the session, before any
		// middleware.
		w, r = %[1]s.Install(w, r)
		// This tree serves only its own procedures, streams, shards, forms
		// and expressions.
		r = %[1]s.InTree(r, templstackTree)
		if r.RequestURI == "*" { // OPTIONS *: no path to clean; the mux answers it
			templstackMux.ServeHTTP(w, r)
			return
		}
		escaped := r.URL.EscapedPath()
		if canonical := templstackCanonical(escaped); canonical != escaped {
			// Another spelling of the path, whatever it names.
			%[1]s.RouteRedirect(w, r, templstackTo(canonical, r), http.StatusTemporaryRedirect)
			return
		}
		if templstackAsset(escaped) {
			templstackAssets.ServeHTTP(w, r)
			return
		}
		form, served, route := templstackForm(templstackMux, r.Method, escaped)
		if route == nil {
			%[2]s.ServeHTTP(w, r)
			return
		}
		in := r
		if served != escaped {
			// The slash form of a route that answers both, or the other form
			// of a page's address: served without the slash, or with it, the
			// address as sent kept for templstackForms.
			u := *r.URL
			u.Path, _ = url.PathUnescape(served) // valid: the escaped path was
			u.RawPath = served
			in = r.WithContext(templstackctx.WithValue(r.Context(), templstackSent{}, r.URL))
			in.URL = &u
		}
		answer, pattern := templstackMux.Handler(in)
		switch {
		case form != escaped:
			// The other form of a page's address.
			to := templstackTo(form, r)
			answer = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				%[1]s.RouteRedirect(w, r, to, http.StatusPermanentRedirect)
			})
		case pattern != "":
			templstackMux.ServeHTTP(w, in)
			return
		default:
			// The mux's 405, never stored, as every error answer.
			notAllowed := answer
			answer = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if w.Header().Get("Cache-Control") == "" {
					w.Header().Set("Cache-Control", "no-store")
				}
				notAllowed.ServeHTTP(w, r)
			})
		}
		// The other form's 308, or the mux's 405 for a method no pattern of
		// the path takes, behind the route's own middleware.
		templstackAnswer(templstackMux, w, in, answer)
	})
}

// templstackAnswer answers r, whose path the mux serves a route under, with
// h once that route's middleware handed it on (RouteAnswer): r goes through
// the mux under the first method templstackMatch looks the route up with,
// so its pattern and path values are the route's, and the middleware sees
// r's own method; a path no method finds a route for is not found.
func templstackAnswer(mux *http.ServeMux, w http.ResponseWriter, r *http.Request, h http.Handler) {
	for _, m := range []string{r.Method, %[4]s} {
		marked := %[1]s.RouteAnswer(r, h)
		marked.Method = m
		if _, pattern := mux.Handler(marked); pattern != "" {
			mux.ServeHTTP(w, marked)
			return
		}
	}
	%[2]s.ServeHTTP(w, r) // no route after all: the path names nothing
}

// templstackTo returns the address p, a canonical escaped path, with the
// raw query of r: a path-absolute reference, never a copy of the request
// URL, which a proxy-style request line gives a scheme and host.
func templstackTo(p string, r *http.Request) string {
	unescaped, _ := url.PathUnescape(p) // valid: the escaped path was
	return (&url.URL{Path: unescaped, RawPath: p, RawQuery: r.URL.RawQuery}).String()
}

// Serves reports whether the tree has something of its own for r's path (a
// page, an endpoint, a browser file of the framework) under any method; it is
// false where Handler would answer with its not-found page. It runs no
// middleware and has no effect: an application with a router of its own asks
// it before handing a request to Handler (docs/routing.md). A path that
// Handler redirects to its canonical spelling is answered for that spelling,
// and the other form of a page's address is answered, by its redirect.
func Serves(r *http.Request) bool {
	if r.RequestURI == "*" { // OPTIONS *: the mux answers it
		return true
	}
	canonical := templstackCanonical(r.URL.EscapedPath())
	form, _, route := templstackForm(templstackRoutes(), r.Method, canonical)
	return templstackAsset(canonical) || form != canonical || route != nil
}

// templstackAsset reports whether p, a canonical escaped path, is the
// framework's browser files or the directory that holds them.
func templstackAsset(p string) bool {
	return strings.HasPrefix(p, %[1]s.AssetsPath) || p == strings.TrimSuffix(%[1]s.AssetsPath, "/")
}

// templstackRoutes returns the mux of the tree's pages and endpoints, which
// Handler and Serves share: built on the first call, and read only after.
var templstackRoutes = sync.OnceValue(func() *http.ServeMux {
	templstackMux := http.NewServeMux()
`, e.support, e.notFound(), e.checkModesCall(routes), e.lookupMethods(routes))
	for _, r := range routes {
		for _, withTail := range r.variants() {
			if r.page.kind == handlerKind {
				e.handler(r, withTail)
			} else {
				e.page(r, withTail)
			}
		}
	}
	b.WriteString(`	return templstackMux
})

`)
	// No pattern names a host (route.patterns), so the path alone decides.
	fmt.Fprintf(b, `// templstackMatch returns the handler of the pattern of mux that matches
// p, a canonical escaped path, under method or else under a method the tree
// serves, or nil. The mux takes a segment that decodes to a slash alone for
// the end of the path (/%%2F for /), so such a path names nothing.
func templstackMatch(mux *http.ServeMux, method, p string) http.Handler {
	if strings.Contains(p+"/", "/%%2F/") {
		return nil
	}
	unescaped, _ := url.PathUnescape(p) // valid: a canonical path is
	u := &url.URL{Path: unescaped, RawPath: p}
	for _, m := range []string{method, %s} {
		if h, pattern := mux.Handler(&http.Request{Method: m, URL: u}); pattern != "" {
			return h
		}
	}
	return nil
}

// templstackSlash reports whether the tree's page addresses end in a slash
// (//templstack:slash).
const templstackSlash = %t

%s`, e.lookupMethods(routes), e.t.slashMode(), formStep)
	if slices.ContainsFunc(routes, func(r *route) bool { return r.page.kind != handlerKind }) {
		fmt.Fprintf(b, `// templstackPage registers a page's handler for its GET pattern, which
// covers HEAD, and for POST on the same path, which serves the submissions of
// forms behind their checks. marked marks both for the form step
// (templstackForms), outside the checks.
func templstackPage(mux *http.ServeMux, pattern string, marked bool, h http.Handler) {
	post := %s.FormPost(h)
	if marked {
		h, post = templstackForms{h, true}, templstackForms{post, true}
	}
	mux.Handle(pattern, h)
	mux.Handle("POST "+strings.TrimPrefix(pattern, "GET "), post)
}

`, e.support)
	}
	b.WriteString(`// templstackCanonical returns the canonical spelling of the escaped path p,
// the normal form of RFC 3986: in each segment between slashes, escapes in
// upper case and an escape of an unreserved character decoded, all else as
// written, but an escaped . or .. kept escaped, data as the mux reads it;
// then the path as ServeMux cleans it: rooted, without dot elements or
// repeated slashes, keeping a trailing slash.
func templstackCanonical(p string) string {
	segments := strings.Split(p, "/")
	for i, s := range segments {
		var b strings.Builder
		for j := 0; j < len(s); j++ {
			if s[j] != '%' {
				b.WriteByte(s[j])
				continue
			}
			e := strings.ToUpper(s[j : j+3]) // valid: an escaped path is
			if c, _ := url.PathUnescape(e); strings.Contains("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~", c) {
				e = c
			}
			b.WriteString(e)
			j += 2
		}
		segments[i] = b.String()
		if v := segments[i]; (v == "." || v == "..") && v != s {
			segments[i] = strings.Repeat("%2E", len(v))
		}
	}
	p = "/" + strings.Join(segments, "/")
	clean := path.Clean(p)
	if p[len(p)-1] == '/' && clean != "/" {
		clean += "/"
	}
	return clean
}

`)
	e.middleware()
	e.tree(routes)
	e.errorPages()
	e.readers(routes, ints)
	return &Output{Source: b.Bytes(), Types: e.paramTypes(), tree: t, routes: routes}
}

// pageList returns the browser runtime's list of pages, as a slice literal:
// the patterns of the pages and the ! entries of the handlers, sorted, one on
// each line, so that a page added to the tree adds a line and changes none.
func pageList(routes []*route) string {
	var pages []string
	for _, r := range routes {
		pages = append(pages, r.pagePatterns()...)
	}
	pages = append(pages, notPages(routes)...)
	slices.Sort(pages)
	pages = slices.Compact(pages)
	var b strings.Builder
	b.WriteString("[]string{\n")
	for _, p := range pages {
		b.WriteString("\t\t" + strconv.Quote(p) + ",\n")
	}
	b.WriteString("\t}")
	return b.String()
}

// page writes the registration of a page inside its layouts, with the tail
// or without, for GET and for the POST of its forms (templstackPage).
func (e *emitter) page(r *route, withTail bool) {
	behind, end := e.routeBehind(r.page.dir)
	fmt.Fprintf(&e.b, "\ttemplstackPage(templstackMux, %q, %t, %s%s.Route(func(%s *http.Request) %s {\n", r.patterns(withTail)[0], e.marked(r), behind, e.support, reqName, e.comp)
	vars, code := e.convert(r, withTail, "return "+e.support+".NoPage()")
	e.b.WriteString(code)
	fmt.Fprintf(&e.b, "\t\treturn %s\n\t}, %s)%s)\n", e.wrap(r.layouts, vars, e.call(r.page, vars)), e.errorPagesOf(r.page.dir), end)
}

// wrap writes view, as the page region, inside layouts, outermost first;
// with no layout, inside the framework's default document.
func (e *emitter) wrap(layouts []*fn, vars map[string]string, view string) string {
	view = e.support + ".PageRegion(" + view + ")"
	if len(layouts) == 0 {
		return e.support + ".Document(" + view + ")"
	}
	for _, l := range slices.Backward(layouts) {
		view = e.support + ".Wrap(" + e.call(l, vars) + ", " + view + ")"
	}
	return view
}

// readers writes the functions that read path values: those the routes
// need.
func (e *emitter) readers(routes []*route, ints bool) {
	b := &e.b
	if slices.ContainsFunc(routes, func(r *route) bool { return r.tail != nil && r.tail.rest }) {
		path, final := "r.URL.EscapedPath()", ""
		if e.t.slashMode() {
			path, final = `strings.TrimSuffix(r.URL.EscapedPath(), "/")`, " The final slash of\n// the path is its form, not a segment."
		}
		fmt.Fprintf(b, `
// templstackRest returns the segments of r's path after the first n, each
// percent-decoded on its own. It reports false when one of them is empty,
// . or .., malformed, or holds a slash, a backslash or a NUL byte.%s
func templstackRest(r *http.Request, n int) ([]string, bool) {
	s := strings.Split(%s, "/")[1+n:]
	for i, segment := range s {
		v, err := url.PathUnescape(segment)
		if err != nil || v == "" || v == "." || v == ".." || strings.ContainsAny(v, "/\\\x00") {
			return nil, false
		}
		s[i] = v
	}
	return s, true
}
`, final, path)
	}
	if len(e.textTypes) > 0 {
		b.WriteString(`
// templstackText reads a path value of a type whose pointer implements
// encoding.TextUnmarshaler; an error means the path names no page.
func templstackText[T any, P interface {
	*T
	encoding.TextUnmarshaler
}](s string) (T, bool) {
	var v T
	if s == "." || s == ".." {
		return v, false
	}
	err := P(&v).UnmarshalText([]byte(s))
	return v, err == nil
}

// The pointer of every path parameter type must implement
// encoding.TextUnmarshaler: for a type that does not, the compiler reports
// it here.
var (
`)
		for _, typ := range e.textTypes {
			fmt.Fprintf(b, "\t_ encoding.TextUnmarshaler = (*%s)(nil)\n", typ)
		}
		b.WriteString(")\n")
	}
	b.WriteString(`
// templstackString reads a string path value: any but . and .., which would
// stand for a directory, and one holding a slash, a backslash or a NUL byte.
func templstackString(s string) (string, bool) {
	return s, s != "." && s != ".." && !strings.ContainsAny(s, "/\\\x00")
}
`)
	if ints {
		b.WriteString(`
// templstackInt reads an int path value, in its canonical decimal form only, so
// that each page has one URL: 042, +42 and -0 name no page.
func templstackInt(s string) (int, bool) {
	v, err := strconv.Atoi(s)
	return v, err == nil && strconv.Itoa(v) == s
}
`)
	}
}

// paramTypes returns the named parameter types the file reads, each with
// the first parameter, by position, that is written with it.
func (e *emitter) paramTypes() []ParamType {
	type use struct {
		p     param
		label string
	}
	var uses []use
	for _, d := range e.t.dirs {
		if d.param != nil {
			uses = append(uses, use{*d.param, "parameter " + d.param.name + " of directory " + d.Rel})
		}
		if d.layout != nil {
			for _, p := range d.layout.params {
				uses = append(uses, use{p, "parameter " + p.name + " of " + d.layout.describe()})
			}
		}
	}
	for _, f := range e.t.pages {
		for _, p := range f.params {
			uses = append(uses, use{p, "parameter " + p.name + " of " + f.describe()})
		}
	}
	fset := e.t.config.Fset
	slices.SortStableFunc(uses, func(a, b use) int {
		pa, pb := fset.Position(a.p.pos), fset.Position(b.p.pos)
		return cmp.Or(strings.Compare(pa.Filename, pb.Filename), cmp.Compare(pa.Line, pb.Line), cmp.Compare(pa.Column, pb.Column))
	})
	var out []ParamType
	for _, u := range uses {
		ref := u.p.ref(e.typeAliases)
		if u.p.pkg == "" || !slices.Contains(e.textTypes, ref) || slices.ContainsFunc(out, func(t ParamType) bool { return t.Ref == ref }) {
			continue
		}
		pos := fset.Position(u.p.pos)
		out = append(out, ParamType{Pkg: u.p.pkg, Name: u.p.tname, Ref: ref,
			Param: Error{File: pos.Filename, Line: pos.Line, Column: pos.Column, Msg: u.label + " has type " + u.p.typ}})
	}
	return out
}

// readParams returns every parameter the generated code reads: those of the
// routes, and those the layouts around error pages take.
func (e *emitter) readParams(routes []*route) []param {
	var out []param
	for _, r := range routes {
		for _, p := range r.params {
			out = append(out, p.param)
		}
		if r.tail != nil {
			out = append(out, r.tail.param)
		}
	}
	for _, d := range e.t.dirs {
		if d.errorPage == nil {
			continue
		}
		_, params := e.t.dirURL(d.Rel)
		for _, p := range params {
			if takenBy(e.t.layouts(d), p.name) {
				out = append(out, p.param)
			}
		}
	}
	return out
}

// isInt reports whether p is read as an int.
func isInt(p param) bool { return p.pkg == "" && p.typ == "int" && !p.rest }

// reader returns the function that converts a path value of p's type, or
// "" for a string.
func (e *emitter) reader(p param) string {
	switch {
	case p.rest:
		return ""
	case p.pkg != "":
		return "templstackText[" + p.ref(e.typeAliases) + "]"
	case p.typ == "int":
		return "templstackInt"
	}
	return "templstackString"
}

type importSpec struct{ alias, path string }

// imports names the support package, the component type's package and
// every package of the tree that the handler calls into, each named by its
// directory. It returns the import specifications sorted
// by path, as gofmt sorts them.
func (e *emitter) imports(routes []*route, read []param) []importSpec {
	config := e.t.config
	e.support = "templstackui"
	specs := []importSpec{{e.support, config.SupportPath}}
	compAlias := e.support
	if config.ComponentPath != config.SupportPath {
		compAlias = "templstackc"
		specs = append(specs, importSpec{compAlias, config.ComponentPath})
	}
	e.comp = compAlias + "." + config.ComponentName

	used := e.t.used(routes)
	e.aliases = map[*dir]string{}
	for _, d := range e.t.dirs[1:] {
		if used[d] {
			e.aliases[d] = nameOf("templstackr", d.Rel)
			specs = append(specs, importSpec{e.aliases[d], d.ImportPath})
		}
	}
	specs = append(specs, e.chainImports()...)
	for _, a := range e.t.attaches {
		specs = append(specs, importSpec{"_", a.path})
	}
	e.typeAliases = map[string]string{}
	// In the order of the directories, the first alias of an import path.
	for _, d := range e.t.dirs[1:] {
		if alias := e.aliases[d]; alias != "" && e.typeAliases[d.ImportPath] == "" {
			e.typeAliases[d.ImportPath] = alias
		}
	}
	for _, p := range read {
		if p.pkg == "" {
			continue
		}
		if p.pkg != e.t.dirs[0].ImportPath && e.typeAliases[p.pkg] == "" {
			e.typeAliases[p.pkg] = typeAlias(e.t.dirs[0].ImportPath, p.pkg)
			specs = append(specs, importSpec{e.typeAliases[p.pkg], p.pkg})
		}
		e.textTypes = append(e.textTypes, p.ref(e.typeAliases))
	}
	slices.Sort(e.textTypes)
	e.textTypes = slices.Compact(e.textTypes)
	slices.SortFunc(specs, func(a, b importSpec) int { return strings.Compare(a.path, b.path) })
	return specs
}

func (e *emitter) ref(f *fn) string {
	if alias := e.aliases[f.dir]; alias != "" {
		return alias + "." + f.name
	}
	return f.name
}

// convert writes the conversion of the route's parameters that need one,
// and returns the expression of every parameter by name. A value that is
// not an int in canonical form means the path names no page. The
// conversion runs inside the page, after the mux matched the pattern, so a
// method other than GET or HEAD on the page's URL gets 405 from the mux
// whatever the value. withTail selects the URL with the tail; fail is the
// statement that answers a path whose parameter does not convert.
func (e *emitter) convert(r *route, withTail bool, fail string) (vars map[string]string, code string) {
	var b strings.Builder
	vars = map[string]string{}
	params := r.params
	if r.tail != nil {
		params = append(slices.Clip(params), *r.tail)
	}
	check := func() { fmt.Fprintf(&b, "\t\tif !%s {\n\t\t\t%s\n\t\t}\n", okName, fail) }
	for i, p := range params {
		tail := r.tail != nil && i == len(params)-1
		switch {
		case tail && !withTail && p.rest:
			vars[p.name] = "[]string{}"
		case tail && !withTail:
			vars[p.name] = "nil"
		case p.rest:
			vars[p.name] = varName(i)
			fmt.Fprintf(&b, "\t\t%s, %s := templstackRest(%s, %d)\n", varName(i), okName, reqName, len(r.segments))
			check()
		case p.used:
			vars[p.name] = varName(i)
			fmt.Fprintf(&b, "\t\t%s, %s := %s(%s)\n", varName(i), okName, e.reader(p.param), pathValue(p.name))
			check()
		default:
			fmt.Fprintf(&b, "\t\tif _, %s := %s(%s); !%s {\n\t\t\t%s\n\t\t}\n", okName, e.reader(p.param), pathValue(p.name), okName, fail)
		}
		if tail && withTail && p.optional {
			vars[p.name] = "&" + vars[p.name]
		}
	}
	return vars, b.String()
}

// handler writes the registration of a handler: one pattern per method it
// lists, or one without a method. A parameter that does not convert gets
// the answer of a path that names nothing (RouteNotFound), behind the
// middleware that already ran: a value no handler takes names no address.
func (e *emitter) handler(r *route, withTail bool) {
	b := &e.b
	patterns := r.patterns(withTail)
	vars, code := e.convert(r, withTail, e.support+".RouteNotFound(templstackNotFound).ServeHTTP(templstackW, "+reqName+")\n\t\t\treturn")
	body := fmt.Sprintf("func(templstackW http.ResponseWriter, %s *http.Request) {\n%s\t\t%s\n\t}", reqName, code, e.call(r.page, vars, "templstackW", reqName))
	body = "http.HandlerFunc(" + body + ")"
	if !r.page.open && !safe(r.page.methods) {
		// Inside Behind, which reads the mark: it refuses before the
		// middleware, so that only an open endpoint takes another site's
		// request to its chain.
		body = e.support + ".RouteProtect(" + body + ")"
	}
	behind, end := e.routeBehind(r.page.dir)
	body = behind + body + end
	marked := e.marked(r)
	if marked {
		body = "templstackForms{Handler: " + body + "}"
	}
	if len(patterns) == 1 {
		fmt.Fprintf(b, "\ttemplstackMux.Handle(%q, %s)\n", patterns[0], body)
		return
	}
	// One function for every method: the block keeps its name local.
	fmt.Fprintf(b, "\t{\n\t\ttemplstackH := %s\n", strings.ReplaceAll(body, "\n", "\n\t"))
	for _, p := range patterns {
		fmt.Fprintf(b, "\t\ttemplstackMux.Handle(%q, templstackH)\n", p)
	}
	b.WriteString("\t}\n")
}

// lookupMethods lists, quoted, the methods under which the handler looks a
// path up: GET, and every method a handler lists.
func (e *emitter) lookupMethods(routes []*route) string {
	methods := []string{"GET"}
	for _, r := range routes {
		for _, m := range r.methods() {
			if !slices.Contains(methods, m) {
				methods = append(methods, m)
			}
		}
	}
	slices.Sort(methods[1:])
	for i, m := range methods {
		methods[i] = strconv.Quote(m)
	}
	return strings.Join(methods, ", ")
}

// call writes the call of a marked function with its path parameters,
// taking each from vars, after the arguments in first.
func (e *emitter) call(f *fn, vars map[string]string, first ...string) string {
	args := first
	for _, p := range f.params {
		args = append(args, vars[p.name])
	}
	return e.ref(f) + "(" + strings.Join(args, ", ") + ")"
}

func pathValue(name string) string {
	return reqName + ".PathValue(" + strconv.Quote(name) + ")"
}

// varName names the variable holding the parameter at index i.
func varName(i int) string { return "templstackP" + strconv.Itoa(i+1) }
