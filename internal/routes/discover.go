package routes

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/styles"
)

// kind is what a directive marks a function as.
type kind int

const (
	pageKind kind = iota
	layoutKind
	errorKind
	handlerKind
	middlewareKind
)

// publicCode is the word of //templstack:middleware publiccode: the
// middleware runs as without it, but guards no browser code (code.go of
// package ui), so the code of the packages at or below its directory stays
// in the public exprs.js, down to a deeper directory whose middleware
// guards code.
const publicCode = "publiccode"

var kinds = map[string]kind{"page": pageKind, "layout": layoutKind, "error": errorKind, "handler": handlerKind, "middleware": middlewareKind}

func (k kind) String() string {
	return [...]string{"page", "layout", "error page", "handler", "middleware"}[k]
}

// dir is a directory of the tree with what its files declare.
type dir struct {
	Dir
	parent    *dir
	param     *param // declared by //templstack:param
	layout    *fn
	errorPage *fn
	// middleware is marked //templstack:middleware: it runs before what the
	// directory and the directories below it serve.
	middleware *fn
	// group is set by //templstack:group: the directory adds no URL segment.
	group bool
	// links is the position of //templstack:links, which makes the
	// package the tree's links package, and linksWhere its file and line.
	links      token.Pos
	linksWhere string
	// server is set by //templstack:server above the package clause of a
	// file: the server alone renders the package's pages; serverReason is
	// the words after the first such mark.
	server       bool
	serverReason string
}

// runtimePath is the package path that the functions of d's package carry
// at run time: main for a root that is a command, else the import path.
func (d *dir) runtimePath() string {
	if d.Rel == "" && d.Package == "main" {
		return "main"
	}
	return d.ImportPath
}

// param is a path parameter: declared by a directory, or a parameter of a
// marked function.
type param struct {
	name, typ string // typ as written; the element type of an optional parameter
	// pkg and tname name a type other than string and int: the import path
	// of the package that declares it, and its name there.
	pkg, tname string
	pos        token.Pos
	where      string // file and line, for messages
	// optional is a last parameter of pointer type, which may be left out
	// of the URL; rest is a last parameter of type []string, which takes
	// every segment after the page's URL, none included.
	optional, rest bool
}

// sameTypeAs reports whether p and q have the same type.
func (p param) sameTypeAs(q param) bool {
	return p.pkg == q.pkg && (p.pkg == "" && p.typ == q.typ || p.pkg != "" && p.tname == q.tname)
}

// written is the type of p as its function declares it.
func (p param) written() string {
	switch {
	case p.rest:
		return "[]string"
	case p.optional:
		return "*" + p.typ
	}
	return p.typ
}

// ref writes the named type of p as a generated file refers to it: by the
// alias of its package among aliases, by import path, or bare.
func (p param) ref(aliases map[string]string) string {
	if alias := aliases[p.pkg]; alias != "" {
		return alias + "." + p.tname
	}
	return p.tname
}

// fn is a function marked by a directive.
type fn struct {
	kind  kind
	name  string
	dir   *dir
	file  string // source name
	pos   token.Pos
	where string
	// params are the path parameters; for an error page, none.
	params []param
	// word is root or bare on a page or a layout that leaves the layouts
	// above it out, publiccode on a middleware that guards no code, or "".
	word string
	// mode is the page mode of a page, ssr=false or csr=false, or "" for
	// the default; at is the position of its directive, for messages.
	mode string
	at   token.Pos
	// server is set on a page whose doc comment holds //templstack:server,
	// and reason is the words after it.
	server bool
	reason string
	// methods are the methods a handler answers, GET answering HEAD too;
	// none means every method.
	methods []string
	// open is set for a handler marked open: other sites may send it
	// requests that change state, so it is not behind the cross-origin
	// protection.
	open bool
}

func (f *fn) describe() string { return f.kind.String() + " " + f.name }

// qualified names f by its package's import path: example.com/app/posts.Index.
func (f *fn) qualified() string { return f.dir.ImportPath + "." + f.name }

// tree is the state of one Generate call.
type tree struct {
	config Config
	errs   ErrorList
	dirs   []*dir // sorted by Rel, so the root comes first
	byRel  map[string]*dir
	pages  []*fn // pages and handlers, in discovery order: directories, then files, sorted
	// attaches are the packages that //templstack:attach attaches, in
	// discovery order.
	attaches []attachment
	// slash is the position of //templstack:slash, which ends the tree's
	// page addresses in a slash, and slashWhere its file and line.
	slash      token.Pos
	slashWhere string
}

func newTree(config Config, dirs []Dir) (*tree, error) {
	byRel := map[string]*dir{}
	t := &tree{config: config, byRel: byRel}
	for _, d := range dirs {
		if !cleanRel(d.Rel) {
			return nil, fmt.Errorf("routes: directory %q is not a clean relative path below the root", d.Rel)
		}
		// Every name is checked, also of a group, a parameter or a directory
		// without pages, as the generated file writes the path in comments.
		if d.Rel != "" && slices.ContainsFunc(strings.Split(d.Rel, "/"), func(name string) bool { return !validSegment(segment(name)) }) {
			return nil, fmt.Errorf("routes: directory %q: %s", d.Rel, segmentNames)
		}
		if _, dup := byRel[d.Rel]; dup {
			return nil, fmt.Errorf("routes: directory %q given twice", d.Rel)
		}
		d.Files = slices.Clone(d.Files)
		slices.SortStableFunc(d.Files, func(a, b File) int { return strings.Compare(a.Name, b.Name) })
		byRel[d.Rel] = &dir{Dir: d}
		t.dirs = append(t.dirs, byRel[d.Rel])
	}
	if byRel[""] == nil {
		return nil, errors.New("routes: no root directory (Rel \"\")")
	}
	slices.SortFunc(t.dirs, func(a, b *dir) int { return strings.Compare(a.Rel, b.Rel) })
	for _, d := range t.dirs[1:] {
		// The nearest directory above that was given: a directory without
		// Go files may be left out.
		for up := path.Dir(d.Rel); d.parent == nil; up = path.Dir(up) {
			if up == "." {
				up = ""
			}
			d.parent = byRel[up]
		}
	}
	return t, nil
}

// cleanRel reports whether rel is "" or a clean relative path without "."
// or ".." elements, the only form whose elements are URL segments.
func cleanRel(rel string) bool {
	return rel == "" || !path.IsAbs(rel) && path.Clean(rel) == rel &&
		!slices.ContainsFunc(strings.Split(rel, "/"), func(e string) bool { return e == "." || e == ".." })
}

// discover reads the directives of every file.
func (t *tree) discover() {
	for _, d := range t.dirs {
		if d.Root && d.Rel != "" && len(d.Files) > 0 {
			t.errorAt(d.Files[0].Syntax.Package, "directory "+d.Rel+" is the root of another route tree, inside this one: a tree has one root")
		}
		for _, f := range d.Files {
			if d.Rel == "" && !generatedStyles(f) {
				t.reservedNames(f.Syntax)
			}
			t.readFile(d, f)
		}
	}
}

// generatedStyles reports whether f is the generated styles file of the
// root, styles_templstack.go starting with its header: like the route
// handler, it may declare names starting with templstack. A hand-written
// file of that name is the application's.
func generatedStyles(f File) bool {
	c := f.Syntax.Comments
	return f.Name == styles.GoFile && len(c) > 0 && c[0].Pos() < f.Syntax.Package &&
		c[0].List[0].Text+"\n" == styles.GoHeader
}

// reserved are the package-level names the generated file declares or
// imports in the root package.
var reserved = []string{"Handler", "Serves", "ServiceWorker", "encoding", "http", "path", "strconv", "strings", "sync", "url"}

// reservedNames reports package-level names of the root package that the
// generated file declares or imports, which would break its build.
func (t *tree) reservedNames(file *ast.File) {
	for _, name := range packageNames(file) {
		switch {
		case slices.Contains(reserved, name.Name):
			t.errorAt(name.Pos(), "the root package declares "+name.Name+", which the generated "+FileName+" declares or imports: rename it")
		case strings.HasPrefix(name.Name, "templstack"):
			t.errorAt(name.Pos(), "the root package declares "+name.Name+": names starting with templstack are reserved for generated code")
		}
	}
}

// packageNames returns the names that file declares at package level.
func packageNames(file *ast.File) []*ast.Ident {
	var names []*ast.Ident
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if decl.Recv == nil {
				names = append(names, decl.Name)
			}
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				switch spec := spec.(type) {
				case *ast.ValueSpec:
					names = append(names, spec.Names...)
				case *ast.TypeSpec:
					names = append(names, spec.Name)
				}
			}
		}
	}
	return names
}

// directive is one //templstack: comment: its word and what follows, as
// words and as written. spaced is set when white space stands between the
// colon and the word, which no mark may have: such a line is no directive
// for gofmt, which rewrites it as a comment (// templstack: word).
type directive struct {
	word   string
	args   []string
	rest   string
	pos    token.Pos
	spaced bool
}

// parseDirective reads c as a //templstack: comment, or reports false.
func parseDirective(c *ast.Comment) (directive, bool) {
	text, ok := strings.CutPrefix(c.Text, "//templstack:")
	if !ok {
		return directive{}, false
	}
	dv := directive{pos: c.Slash}
	if fields := strings.Fields(text); len(fields) > 0 {
		dv.word, dv.args = fields[0], fields[1:]
		dv.spaced = strings.TrimLeft(text, " \t") != text
		dv.rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), dv.word))
	}
	return dv, true
}

// AsksForLinks reports whether f, parsed with its comments, carries
// //templstack:links as discovery records it: a line comment above the
// package clause, without arguments.
func AsksForLinks(f *ast.File) bool {
	for _, group := range f.Comments {
		for _, c := range group.List {
			if dv, ok := parseDirective(c); ok && dv.word == "links" && !dv.spaced && len(dv.args) == 0 && dv.pos < f.Package {
				return true
			}
		}
	}
	return false
}

// readFile records the directives of one file. Every //templstack: comment is
// read, so a mistyped or misplaced directive is an error, not ignored.
func (t *tree) readFile(d *dir, f File) {
	docs := map[*ast.CommentGroup]*ast.FuncDecl{}
	for _, decl := range f.Syntax.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Doc != nil {
			docs[fd.Doc] = fd
		}
	}
	marked := map[*ast.FuncDecl]bool{}
	for _, group := range f.Syntax.Comments {
		for _, c := range group.List {
			dv, ok := parseDirective(c)
			fd := docs[group]
			if !ok {
				if msg := nearMark(c.Text, c.Pos() < f.Syntax.Package); msg != "" {
					t.errorAt(c.Slash, msg)
				}
				continue
			}
			if dv.spaced {
				t.errorAt(c.Slash, "//templstack: "+dv.word+" has white space after the colon, so gofmt takes it for a comment and rewrites it as one, "+
					"which marks nothing: write //templstack:"+dv.word)
				continue
			}
			k, known := kinds[dv.word]
			_, _, wordsMsg := pageWords(dv.args)
			switch {
			case dv.word == "param":
				t.dirParam(d, f, dv)
			case dv.word == "group" || dv.word == "links" || dv.word == "slash":
				t.packageDirective(d, f, dv)
			case dv.word == "attach":
				t.attachDirective(d, f, dv)
			case dv.word == "server":
				t.serverDirective(d, f, dv, fd)
			case dv.word == "notfound":
				t.errorAt(c.Slash, "//templstack:notfound is replaced by //templstack:error: write //templstack:error above templ Name(status int), "+
					"which renders for a path that names no page (status 404) and for a page that fails (status 500)")
			case !known:
				t.errorAt(c.Slash, "unknown directive //templstack:"+dv.word)
			case k == pageKind && wordsMsg != "":
				t.errorAt(c.Slash, wordsMsg)
			case k == layoutKind && (len(dv.args) > 1 || len(dv.args) == 1 && dv.args[0] != "root" && dv.args[0] != "bare"):
				t.errorAt(c.Slash, wordsMessage("layout"))
			case k == handlerKind && !methodList(withoutOpen(dv.args)):
				t.errorAt(c.Slash, "//templstack:handler takes HTTP methods in upper case, each once, and last the word open for an endpoint that other sites may call, "+
					"such as //templstack:handler GET POST or //templstack:handler POST open; without methods every method reaches the handler")
			case k == handlerKind && isOpen(dv.args) && len(dv.args) > 1 && safe(withoutOpen(dv.args)):
				t.errorAt(c.Slash, "//templstack:handler "+strings.Join(dv.args, " ")+": open lets other sites send requests that change state, "+
					"and GET, HEAD and OPTIONS reach the handler from any site anyway: leave open out")
			case k == errorKind && len(dv.args) > 0:
				t.errorAt(c.Slash, "//templstack:error takes no arguments")
			case k == middlewareKind && (len(dv.args) > 1 || len(dv.args) == 1 && dv.args[0] != publicCode):
				t.errorAt(c.Slash, "//templstack:middleware takes no word or the word publiccode: //templstack:middleware publiccode runs the middleware as without it, "+
					"but leaves the browser code of the packages at or below its directory public, in exprs.js, for a middleware that guards nothing (a logger, one that resolves the visitor)")
			case fd == nil:
				t.errorAt(c.Slash, "//templstack:"+dv.word+" must be in the doc comment of a function declaration: directly above it, with no blank line between")
			case fd.Recv != nil:
				t.errorAt(c.Slash, "//templstack:"+dv.word+" marks a method; it must mark a function")
			case marked[fd]:
				t.errorAt(c.Slash, "function "+fd.Name.Name+" has a second templstack directive")
			default:
				marked[fd] = true
				t.function(d, f, fd, k, dv)
			}
		}
	}
}

// methodList reports whether args are HTTP methods in upper case, each
// once.
func methodList(args []string) bool {
	for i, m := range args {
		if m == "" || strings.Trim(m, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" || slices.Contains(args[:i], m) {
			return false
		}
	}
	return true
}

// isOpen reports whether the last word of a handler's directive is open.
func isOpen(args []string) bool { return len(args) > 0 && args[len(args)-1] == "open" }

// withoutOpen returns the words of a handler's directive without a last
// open.
func withoutOpen(args []string) []string {
	if isOpen(args) {
		return args[:len(args)-1]
	}
	return args
}

// safe reports whether methods lists only methods that change no state:
// GET, HEAD and OPTIONS; an empty list means every method, so it is not.
func safe(methods []string) bool {
	return len(methods) > 0 && !slices.ContainsFunc(methods, func(m string) bool { return m != "GET" && m != "HEAD" && m != "OPTIONS" })
}

// methods returns the methods a handler registers for: those listed, HEAD
// left out beside GET, whose pattern answers HEAD too.
func methods(args []string) []string {
	if slices.Contains(args, "GET") {
		args = slices.DeleteFunc(slices.Clone(args), func(m string) bool { return m == "HEAD" })
	}
	return args
}

// packageDirective records //templstack:group, //templstack:links or
// //templstack:slash, which belong above the package clause. Any comment
// there counts, not only the doc comment: templ writes each line of the
// comment above a template's package clause as a comment of its own,
// separated by blank lines, so in the Go of a template the directive is
// never part of the package's doc comment.
func (t *tree) packageDirective(d *dir, f File, dv directive) {
	switch {
	case dv.pos > f.Syntax.Package:
		t.errorAt(dv.pos, "//templstack:"+dv.word+" must be above the package clause: put it in the comment above package "+f.Syntax.Name.Name)
	case len(dv.args) > 0:
		t.errorAt(dv.pos, "//templstack:"+dv.word+" takes no arguments")
	case d.Rel == "" && dv.word == "group":
		t.errorAt(dv.pos, "the root directory cannot be a group: its URL is /")
	case dv.word == "slash" && d.Rel != "":
		t.errorAt(dv.pos, "//templstack:slash sets the address form of the whole route tree, so it belongs in the root package: "+
			"put it above the package clause of a file in the root directory")
	case dv.word == "slash" && t.slash != token.NoPos:
		t.errorAt(dv.pos, "a second //templstack:slash in this route tree, which already has one at "+t.slashWhere+": give it once")
	case dv.word == "slash":
		t.slash, t.slashWhere = dv.pos, t.where(d, f.Name, dv.pos)
	case d.Rel == "":
		t.errorAt(dv.pos, "the root package cannot hold the typed links, since every page package imports them and the root imports every page package: "+
			"put //templstack:links in a package of its own, such as links/links.go")
	case dv.word == "group":
		d.group = true
	case d.links == token.NoPos:
		d.links, d.linksWhere = dv.pos, t.where(d, f.Name, dv.pos)
	}
}

// serverDirective checks //templstack:server, which keeps a page rendered by
// the server only: in the doc comment of a page, beside //templstack:page,
// or above the package clause, for the pages of the package; in the doc
// comment of a component, it keeps the component out of the browser's
// renders. Free words after it are its reason. The template generator
// reads it (templgen's page check and servermark.go), and the page modes
// refuse it on a page (checkMode); fd is the function whose doc comment
// holds it, or nil.
func (t *tree) serverDirective(d *dir, f File, dv directive, fd *ast.FuncDecl) {
	switch {
	case dv.pos < f.Syntax.Package:
		if !d.server {
			d.server, d.serverReason = true, dv.rest
		}
	case fd != nil:
	default:
		t.errorAt(dv.pos, "//templstack:server marks a page or a component: put it in the doc comment of one, or above the package clause")
	}
}

// dirParam records //templstack:param name type. The type is read in file, so
// a qualified type names a package that file imports.
func (t *tree) dirParam(d *dir, file File, dv directive) {
	args, pos := dv.args, dv.pos
	if len(args) != 2 || !token.IsIdentifier(args[0]) || args[0] == "_" {
		t.errorAt(pos, "//templstack:param needs a parameter name and a type: //templstack:param name string")
		return
	}
	expr, err := parser.ParseExpr(args[1])
	if err != nil {
		t.errorAt(pos, "parameter "+args[0]+" has type "+args[1]+"; "+dirParamTypes)
		return
	}
	pkg, tname, msg := t.resolveType(d, file.Syntax, expr)
	switch {
	case msg == dirParamTypes:
		t.errorAt(pos, "parameter "+args[0]+" has type "+args[1]+"; "+msg+convertClause(expr))
	case msg != "":
		t.errorAt(pos, "parameter "+args[0]+" has type "+args[1]+"; "+msg)
	case d.Rel == "":
		t.errorAt(pos, "the root directory cannot be a parameter: its URL is /")
	case d.param != nil:
		t.errorAt(pos, "directory "+d.Rel+" already declares parameter "+d.param.name+" at "+d.param.where)
	default:
		// The type as parsed, not as written: the word may hold a comment.
		d.param = &param{name: args[0], typ: types.ExprString(expr), pkg: pkg, tname: tname, pos: pos, where: t.where(d, file.Name, pos)}
	}
}

// serverMark reports whether the comment group g holds
// //templstack:server, and returns the words after the first one.
func serverMark(g *ast.CommentGroup) (marked bool, reason string) {
	for _, c := range g.List {
		if dv, ok := parseDirective(c); ok && dv.word == "server" {
			return true, dv.rest
		}
	}
	return false, ""
}

// function records a marked function after checking its signature.
func (t *tree) function(d *dir, file File, fd *ast.FuncDecl, k kind, dv directive) {
	args := dv.args
	f := &fn{kind: k, name: fd.Name.Name, dir: d, file: file.Name, pos: fd.Name.Pos(), where: t.where(d, file.Name, fd.Name.Pos()), at: dv.pos}
	switch k {
	case handlerKind:
		f.open = isOpen(args)
		f.methods = methods(withoutOpen(args))
	case pageKind:
		f.word, f.mode, _ = pageWords(args)
		f.server, f.reason = serverMark(fd.Doc)
	default:
		f.word = strings.Join(args, "")
	}
	if f.name == "_" {
		t.errorAt(f.pos, "a "+k.String()+" cannot be named _: the route handler calls it by name")
		return
	}
	if !t.signature(f, fd, file.Syntax) {
		return
	}
	if d.Rel != "" && !ast.IsExported(f.name) {
		t.errorAt(f.pos, f.describe()+" must be exported: the route handler calls it from the root package")
		return
	}
	switch k {
	case handlerKind:
		t.pages = append(t.pages, f)
	case pageKind:
		for _, other := range t.pages {
			if other.kind == pageKind && other.dir == d && other.file == file.Name {
				t.errorAt(f.pos, "a second page in "+file.Name+", which already has page "+other.name+": a file holds at most one page")
				return
			}
		}
		t.pages = append(t.pages, f)
	case layoutKind:
		if f.word != "" && d.Rel == "" {
			t.errorAt(f.pos, "the root layout has no layout above it to leave out: write //templstack:layout")
			return
		}
		if d.layout != nil {
			t.errorAt(f.pos, "a second layout in this directory, which already has layout "+d.layout.name+" at "+d.layout.where+": a directory holds at most one layout")
			return
		}
		d.layout = f
	case errorKind:
		if d.errorPage != nil {
			t.errorAt(f.pos, "a second error page in this directory, which already has error page "+d.errorPage.name+" at "+d.errorPage.where+": a directory holds at most one error page")
			return
		}
		d.errorPage = f
	case middlewareKind:
		if d.middleware != nil {
			t.errorAt(f.pos, "a second middleware in this directory, which already has middleware "+d.middleware.name+" at "+d.middleware.where+
				": a directory holds at most one middleware; compose two in Go, as return First(Second(next))")
			return
		}
		d.middleware = f
	}
}

// where names a position for messages: the source file below the root, and
// the line.
func (t *tree) where(d *dir, file string, pos token.Pos) string {
	return path.Join(d.Rel, file) + ":" + strconv.Itoa(t.config.Fset.Position(pos).Line)
}

func (t *tree) errorAt(pos token.Pos, msg string) {
	p := t.config.Fset.Position(pos)
	t.errs = append(t.errs, Error{File: p.Filename, Line: p.Line, Column: p.Column, Msg: msg})
}
