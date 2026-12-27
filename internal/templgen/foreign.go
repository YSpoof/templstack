package templgen

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/gosrc"
)

// Components of other packages of the module: a block or a page's view
// calls pkg.Component(args) with the component's form as its own package
// built it (componentform.go). The generator keeps the forms of every
// template of each package it generates (keepForms); a package no run
// generated is generated in memory when a block first calls one of its
// components, and must then be what its generated files on disk hold,
// which the program compiles. Only strings cross from one package to
// another: JavaScript, table keys, field names; never the objects of one
// package's type check, which are not those another package's check sees.
//
// A block that renders a component of another package refers to that
// package's tables: its file's init registers them with RegisterUses, by
// table entry, with a fingerprint of each table's source as the run that
// built the block saw it, which the program checks at start-up; and its
// start comment checks that the request may load them (rx/ref BlockOpen).
// A page's view renders such a component only when its tables are in the
// view's own code group or in none (guardStop). The markup of a component
// is code of its package, with markers or without: a block or a view
// copies it only where the middleware that guards that code runs for every
// request that loads it (guardOf, stopGuardedCode).

// staleError refuses a component of a package whose generated files on
// disk are not what its templates generate.
type staleError struct{ file string }

func (e staleError) Error() string {
	return e.file + " is not what its template generates now: generate both packages in one run, as templstack generate ./..."
}

// callForeign returns the reference of the form of fn, a component of
// another package that the template calls as name, at at, and whether the
// form takes children; false when the call stops the builder.
func (bb *blockBuilder) callForeign(name string, fn *types.Func, call *ast.CallExpr, at parser.Position) (string, bool, bool) {
	f, stop := bb.r.foreignForm(fn, name, "", bb.page, call)
	switch {
	case stop != "":
		bb.failCall(at, stop, fn)
		return "", false, false
	case f == nil:
		bb.fail(at, fmt.Sprintf(stopGoComponent, name))
		return "", false, false
	case !bb.page && f.nested:
		bb.fail(at, fmt.Sprintf(stopNested, name))
		return "", false, false
	case bb.c.shard && f.state:
		bb.fail(at, stopShardState)
		return "", false, false
	case f.server != "":
		bb.fail(at, fmt.Sprintf(stopServerMarked, name, f.serverOther))
		return "", false, false
	case bb.all != nil && f.stop != nil:
		bb.failCall(at, fmt.Sprintf(stopCallee, name, f.stop.what), fn)
	}
	if stop := bb.r.guardStop(f, name, bb.page); stop != "" {
		bb.fail(at, stop)
		return "", false, false
	}
	dir := bb.r.f.gen.loader.Dir(fn.Pkg())
	if why := bb.r.f.gen.guardOf(dir, bb.r.pkgPath, bb.page, true); why != (guardWhy{}) {
		bb.fail(at, why.stop(stopGuardedCode, stopTreeUnread, name, fn.Pkg().Path()))
		return "", false, false
	}
	ref := ""
	if bb.all == nil {
		ref = bb.foreignRef(f, name, at)
	}
	if bb.c.shard && f.hidden {
		bb.failHidden(name, at)
	}
	return ref, f.children, true
}

// foreignRef returns the JavaScript of the reference of f, the form of a
// component of another package that the template calls as name.
func (bb *blockBuilder) foreignRef(f *componentForm, name string, at parser.Position) string {
	ref, ok := bb.known(f.name, strings.TrimSuffix(f.name, "#key"))
	if !ok {
		ref = bb.withForm(f, name, true, at)
	}
	return bb.withHandles(ref, f, name, at)
}

// foreignForm returns the form of fn, a component of another package that
// the template calls as name at call, with suffix ("" or "#key"), for a
// view when page; nil for a component written in Go; or the stop of the
// call. A package whose generated files on disk are stale is an error of
// the file too.
func (r *rewriter) foreignForm(fn *types.Func, name, suffix string, page bool, call *ast.CallExpr) (*componentForm, string) {
	g := r.f.gen
	if g == nil || fn == nil || fn.Pkg() == nil {
		return nil, fmt.Sprintf(stopForeign, name)
	}
	dir := g.loader.Dir(fn.Pkg())
	if !r.sameModule(fn.Pkg().Path(), dir) {
		return nil, fmt.Sprintf(stopForeign, name)
	}
	if err := g.generated(dir); err != nil {
		if stale, ok := errors.AsType[staleError](err); ok {
			r.errorAt(call.Pos(), fmt.Sprintf("calls %s: %v", name, stale))
		}
		return nil, fmt.Sprintf(stopUnresolved, name, firstLine(err))
	}
	return g.forms[formKey{fn.Pkg().Path() + "." + fn.Name() + suffix, page}], ""
}

// foreignFunc returns the function call calls when it is no method and
// belongs to a package other than the template's and ui, else nil.
func (r *rewriter) foreignFunc(call *ast.CallExpr) *types.Func {
	fn := funcOf(r.pkg.Info, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg() == r.pkg.Types || fn.Pkg().Path() == uiPath || fn.Type().(*types.Signature).Recv() != nil {
		return nil
	}
	return fn
}

// foreignCall returns the form of the component of another package that
// n calls, for a view when page, or nil.
func (r *rewriter) foreignCall(n *parser.TemplElementExpression, suffix string, page bool) *componentForm {
	return r.foreignOf(r.callAt(n.Expression), suffix, page)
}

// foreignOf returns the form of the component of another package that call
// calls, for a view when page, or nil.
func (r *rewriter) foreignOf(call *ast.CallExpr, suffix string, page bool) *componentForm {
	if call == nil || r.nested[call] != nil {
		return nil
	}
	fn := r.foreignFunc(call)
	if fn == nil {
		return nil
	}
	f, stop := r.foreignForm(fn, fn.Name(), suffix, page, call)
	if stop != "" {
		return nil
	}
	return f
}

// foreignEffect reports whether the component of another package that call
// calls may hold an Effect. One of a package whose generated files are stale
// may: scopes named for no Effect change no path, one left out gives two
// Effects the same.
func (r *rewriter) foreignEffect(call *ast.CallExpr) bool {
	f, stale := r.foreignValue(call)
	return stale || f != nil && f.effect
}

// foreignValue is foreignOf for a call a block may only make a value of, and
// whether its package's generated files are stale. That error is the
// builder's to raise, at a call it renders: a block that stops before it is
// no error.
func (r *rewriter) foreignValue(call *ast.CallExpr) (f *componentForm, stale bool) {
	errs := len(r.errs)
	f = r.foreignOf(call, "", false)
	stale = len(r.errs) > errs
	r.errs = r.errs[:errs]
	return f, stale
}

// sameModule reports whether the package path, in dir, belongs to the
// module of the file, by the rule of functions (sources): its import path
// is under the module's, and the nearest go.mod above it is the module's.
// Unlike functions, the framework's own packages count when the module is
// the framework's: a component is not translated, only built.
func (r *rewriter) sameModule(pkgPath, dir string) bool {
	root := moduleRoot(filepath.Dir(r.f.templPath))
	module, _ := ImportPath(root)
	return module != "" && (pkgPath == module || strings.HasPrefix(pkgPath, module+"/")) && dir != "" && moduleRoot(dir) == root
}

// generated returns the error of the generation of the package in dir,
// generating it in memory, its files compared with those on disk, when no
// run generated it.
func (g *Generator) generated(dir string) error {
	if err, ok := g.loaded[dir]; ok {
		return err
	}
	extra := g.extra
	g.extra = nil
	files, err := g.generateAside(dir)
	g.extra = extra
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if disk, rerr := gosrc.ReadRegular(filepath.Join(dir, name)); err == nil && (rerr != nil || !bytes.Equal(disk, files[name])) {
			err = staleError{filepath.Join(dir, name)}
		}
	}
	g.loaded[dir] = err
	return err
}

// keepForms keeps the forms of every template of the files of rs, the
// rewriters of the package in dir, for blocks and views of other packages,
// with their places from the module's root, and the source of each table,
// and returns the templates' qualified names. It leaves the rewriters'
// errors and warnings as they were.
func (g *Generator) keepForms(rs []*rewriter, dir string) (names []string) {
	rel, _ := filepath.Rel(moduleRoot(dir), dir)
	rel = filepath.ToSlash(rel)
	for _, r := range rs {
		if r.f.table != "" {
			g.tables[r.key] = r.f.table
		}
		errs, warns := len(r.errs), len(r.warns)
		for _, n := range r.f.t.Nodes {
			h, ok := n.(*parser.HTMLTemplate)
			if !ok || templateName(h) == "" {
				continue
			}
			name := r.qualified(templateName(h))
			names = append(names, name)
			g.keepDocument(r, h, rel)
			g.keepRuntimeFact(name, r, h, rel)
			key := rowKeyAttr(rowElement(h.Children))
			for _, page := range []bool{false, true} {
				g.forms[formKey{name, page}] = fromRoot(r.keptForm(formKey{name, page}, h, componentBody(r, h)), rel)
				if key != nil {
					g.forms[formKey{name + "#key", page}] = fromRoot(r.keptForm(formKey{name + "#key", page}, h, keyBody(h, key)), rel)
				}
			}
		}
		r.errs, r.warns = r.errs[:errs], r.warns[:warns]
	}
	return names
}

// keptForm is formOf for keepForms, which builds the form of every
// template, also of those no block calls: a panic of the builder stops the
// form, named as a defect, instead of the command.
func (r *rewriter) keptForm(key formKey, h *parser.HTMLTemplate, body func(cb *blockBuilder) string) (f *componentForm) {
	defer func() {
		if p := recover(); p != nil {
			r.pf.building = nil
			f = &componentForm{name: key.name, stop: &blockStop{fmt.Sprintf(stopDefect, p), r.place(h.Range.From)}}
		}
	}()
	return r.formOf(key, h, body, nil)
}

// fromRoot returns f with the places of its stop and of its reads
// (componentReads) from the module's root, rel being its package's
// directory from there.
func fromRoot(f *componentForm, rel string) *componentForm {
	if f.stop == nil && f.pageReads == nil {
		return f
	}
	c := *f
	if f.stop != nil {
		c.stop = &blockStop{f.stop.what, rooted(rel, f.stop.where)}
	}
	if cr := f.pageReads; cr != nil {
		reads := *cr
		reads.at, reads.unread = rooted(rel, cr.at), nil
		for _, u := range cr.unread {
			reads.unread = append(reads.unread, unreadRead{u.name, rooted(rel, u.at), u.fields})
		}
		c.pageReads = &reads
	}
	return &c
}

// rooted returns the place at, as the builder of a file of the package rel
// from the module's root writes it, from that root: a place in another
// package is so already, and no place stays none.
func rooted(rel, at string) string {
	if at == "" || strings.Contains(at, "/") {
		return at
	}
	return path.Join(rel, at)
}

// usesRegistration returns the line of the file's init that registers the
// tables of other packages its blocks use, by table entry, and those of its
// views, each with the fingerprint of its source, with the components of
// other packages whose forms its blocks and views copied, each with the
// fingerprint of its forms, or "".
func (r *rewriter) usesRegistration() string {
	if len(r.fileUses) == 0 {
		return ""
	}
	var entries, prints []string
	for _, n := range slices.Sorted(maps.Keys(r.uses)) {
		entries = append(entries, strconv.Itoa(n)+": {"+quoteAll(r.uses[n])+"}")
	}
	for _, key := range slices.Sorted(maps.Keys(r.fileUses)) {
		fp := Fingerprint(r.f.gen.tables[key])
		if strings.Contains(key, ".") {
			fp = r.f.gen.formPrint(key)
		}
		prints = append(prints, strconv.Quote(key)+": "+strconv.Quote(fp))
	}
	return fmt.Sprintf("\ttemplstackui.RegisterUses(%q, map[int][]string{%s}, map[string]string{%s})\n", r.key, strings.Join(entries, ", "), strings.Join(prints, ", "))
}

// Fingerprint returns the fingerprint of the source of a table as
// RegisterUses checks it: the first 8 hexadecimal digits of its SHA-256.
func Fingerprint(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:4])
}

// FormsFile is the generated file of a package that registers the
// fingerprint of the forms of its components (formsRegistration), with
// Header. It was named templstack_forms_templ.go before, a name templ's own
// command deletes as the output of a missing template: the stale sweep
// (Stale) removes a file of the old name with the header, as it removes the
// output of any template that is gone, so an application generated then
// needs no step of its own. A template named templstack_forms.templ would
// own that name again; it is an ordinary template.
const FormsFile = "forms_templstack.go"

// formPrint returns the fingerprint of the forms of the component
// qualified as keepForms kept them, a block's and a view's, of the
// component and of its key, with the handles each takes and whether it
// renders what it is given or hides a State, a form that does not build, or
// of a template marked //templstack:server, as "-"; "" when
// none builds. A block or a view of another package that copied one of
// them was generated against that fingerprint: RegisterUses checks it
// against the one RegisterForms registered, so a change of the component's
// markup with its package alone generated again is refused at start-up,
// and a change of another component is not.
func (g *Generator) formPrint(qualified string) string {
	var sources []string
	built := false
	for _, f := range g.formsOf(qualified) {
		if f == nil || f.stop != nil || f.floats || f.server != "" {
			sources = append(sources, "-")
			continue
		}
		source := f.source
		if f.given {
			source += "\x02given" // its callers name their scopes (rendersGiven)
		}
		if f.hidden {
			source += "\x02hidden" // as do those of one that hides a State (hidesState)
		}
		for _, h := range f.handles {
			source += "\x01" + h.qualified() + ":" + h.typ // what its callers capture
		}
		sources, built = append(sources, source), true
	}
	if !built {
		return ""
	}
	return Fingerprint(strings.Join(sources, "\x00"))
}

// formsOf returns the four forms keepForms keeps of the component
// qualified: a block's and a view's, of the component and then of its key;
// nil for one it did not keep.
func (g *Generator) formsOf(qualified string) []*componentForm {
	var forms []*componentForm
	for _, name := range []string{qualified, qualified + "#key"} {
		for _, page := range []bool{false, true} {
			forms = append(forms, g.forms[formKey{name, page}])
		}
	}
	return forms
}

// formsRegistration returns FormsFile of a package named name whose
// templates are named qualified, or nil when none of them has a form that
// builds or the package is a command, which no package imports.
func (g *Generator) formsRegistration(name string, qualified []string) []byte {
	var prints []string
	for _, q := range slices.Sorted(slices.Values(qualified)) {
		if fp := g.formPrint(q); fp != "" {
			prints = append(prints, "\t\t"+strconv.Quote(q)+": "+strconv.Quote(fp)+",\n")
		}
	}
	if name == "main" || len(prints) == 0 {
		return nil
	}
	return []byte(Header + "\n// templstack: the fingerprints of the browser forms of the components of this package.\n\npackage " + name +
		"\n\nimport templstackui \"" + genPath + "\"\n\n// init registers the fingerprint of the browser forms of each component of this package, which\n" +
		"// the blocks and views of other packages that copied them check at start-up.\nfunc init() {\n\ttemplstackui.RegisterForms(map[string]string{\n" +
		strings.Join(prints, "") + "\t})\n" + g.handlesRegistration(qualified) + "}\n")
}

// pathOf returns the import path of pkg: the file's own package is checked
// under another path.
func (r *rewriter) pathOf(pkg *types.Package) string {
	if pkg == r.pkg.Types {
		return r.pkgPath
	}
	return pkg.Path()
}

// quoteAll returns the strings of list quoted, joined by commas.
func quoteAll(list []string) string {
	q := make([]string, len(list))
	for i, s := range list {
		q[i] = strconv.Quote(s)
	}
	return strings.Join(q, ", ")
}

// namedReads returns the fields of named structs that the function fd, and
// the functions of the package it calls, read, as PKGPATH.Type.Field,
// sorted: strings, which another package's type check compares as its own.
func (r *rewriter) namedReads(fd *ast.FuncDecl) []string {
	var out []string
	spans, visited := []ast.Node{fd}, map[*ast.FuncDecl]bool{fd: true}
	for len(spans) > 0 {
		span := spans[0]
		spans = spans[1:]
		ast.Inspect(span, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return !r.unrendered[n]
			case *ast.SelectorExpr:
				if s := r.pkg.Info.Selections[n]; s != nil && s.Kind() == types.FieldVal {
					if name := r.fieldName(s); name != "" {
						out = append(out, name)
					}
				}
			case *ast.CallExpr:
				if d := r.funcDecl(n); d != nil && !visited[d] {
					visited[d] = true
					spans = append(spans, d)
				}
			}
			return true
		})
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// fieldName returns the field that s selects as PKGPATH.Type.Field, Type
// being the named struct type that declares it; "" for a field of a struct
// without a name. The file's own package is named by its import path,
// which its check does not use.
func (r *rewriter) fieldName(s *types.Selection) string {
	t := s.Recv()
	for i, k := range s.Index() {
		if p, ok := t.Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			return ""
		}
		if i < len(s.Index())-1 {
			t = st.Field(k).Type()
			continue
		}
		if n, ok := types.Unalias(t).(*types.Named); ok && n.Obj().Pkg() != nil {
			return r.pathOf(n.Obj().Pkg()) + "." + n.Obj().Name() + "." + st.Field(k).Name()
		}
	}
	return ""
}
