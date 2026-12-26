package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Component forms: a block or a page's view renders a component it calls
// with the component's function, its form. A form is built once per run,
// in the component's own file, by that file's rewriter: the markers and
// the blocks of the component stay entries of its own file's table, which
// its Go writes on the server too, and the form refers to them as the
// server does. It is copied into the table of each file whose blocks or
// views call it, before the block's function, or as a constant of the
// view. A form refers to the forms it calls by placeholder, resolved where
// it is copied; nothing of it is written where no block or view calls it.

// componentForm is the function of a component, or of the key of the
// element it starts with (componentKeyRef), for a block or for a page's
// view.
type componentForm struct {
	// name is the component's name qualified by its package's import path,
	// with "#key" for the function of its key.
	name string
	// stop is what keeps the component on the server, with its place;
	// cycle tells that it comes from a call of a component being built
	// (stopRecursive), which depends on where the build started: such a
	// form is built again at each call.
	stop  *blockStop
	cycle bool
	// floats tells that the component's Go multiplies floating-point
	// values: the conversions a block writes would change the Go of the
	// component for every caller.
	floats bool
	// server is, for a component marked //templstack:server, which is
	// never built for the browser, how to place it as an island
	// (servermark.go), and serverOther how a caller of another package
	// places it; "" for any other.
	server, serverOther string
	// source is () => (b, p0, ...) => BODY, with the forms it calls as
	// placeholders; deps are those forms, in the order first called.
	source string
	deps   []*componentForm
	// warns and notes are the builder's for the component's own body
	// (blockBuilder), which a builder that copies the form takes.
	warns ErrorList
	notes []string
	// tables are the tables its markers and blocks, and those of the forms
	// it calls, refer to: each key with its package's directory. reads
	// are the fields of named structs its Go and theirs reads, as
	// PKGPATH.Type.Field (namedReads): what a block of another package
	// learns of the values it passes (blockpublic.go). nested tells that
	// it holds a block of its own; state that it, or a component it calls,
	// declares state; given that it renders children or a component value
	// it is given (rendersGiven), whose state its caller holds then; effect
	// that it, or a component it calls, holds an Effect (holdsEffect); hidden
	// that a State may run in a component value they make (hidesState).
	tables                               map[string]string
	reads                                []string
	nested, state, given, effect, hidden bool
	// children tells that the component's tree writes { children... }: its
	// form takes the children's function as its last parameter, ch
	// (blockchildren.go).
	children bool
	// handles are the handles of its package it reads, and those the
	// forms it calls read, in the order first read: its form takes them
	// after b (formhandles.go).
	handles []formHandle
	// pageReads are, for a view's form, its reads as the reads export of
	// a page that renders it lists them (componentreads.go).
	pageReads *componentReads
}

// formKey is a form's key: its name and whether it is a view's, where a
// block of the component is written by reference (pageview.go).
type formKey struct {
	name string
	page bool
}

// packageForms is what the rewriters of the files of one package share:
// the rewriter of the file of each template, by name; the forms built so
// far; and the names of the forms being built, outermost first.
type packageForms struct {
	owners   map[string]*rewriter
	forms    map[formKey]*componentForm
	building []string
	// passwordStops are the stops of the spreads and calls whose password
	// inputs the generator cannot follow (passwords.go).
	passwordStops map[*ast.CallExpr]string
	// pathStops are those of the spreads and calls whose field path the
	// generator cannot follow (helperpaths.go).
	pathStops map[*ast.CallExpr]string
	// refs are the functions of the package that each of them refers to
	// (literalcalls.go).
	refs map[*types.Func]map[*types.Func]bool
}

// qualified returns name, a name of the file's package, qualified by the
// package's import path.
func (r *rewriter) qualified(name string) string { return r.pkgPath + "." + name }

// formOf returns the form key of the template h of the file, which body
// builds the first time. A builder that collects every stop, all, builds
// it each time, adding the stops of its body to all; such a form is not
// kept (pagestops.go).
func (r *rewriter) formOf(key formKey, h *parser.HTMLTemplate, body func(cb *blockBuilder) string, all *stopSet) *componentForm {
	if f := r.pf.forms[key]; f != nil && all == nil {
		return f
	}
	f := &componentForm{name: key.name, tables: map[string]string{}, nested: r.hasCandidate(h.Children), state: r.declaresState(h.Children),
		given: r.rendersGiven(h.Children), effect: r.holdsEffect(h.Children), hidden: r.hidesState(h.Children), children: r.rendersChildren(h.Children)}
	name := templateName(h)
	fd := r.templateDecl(h)
	if fd == nil {
		f.stop = &blockStop{fmt.Sprintf(stopNoFunction, name), r.place(h.Expression.Range.From)}
		return f
	}
	if f.server, f.serverOther = r.islandHint(fd); f.server != "" {
		return f
	}
	cb := &blockBuilder{r: r, c: &candidate{at: h.Expression.Range.From}, start: fd.Pos(), end: fd.End(), locals: map[types.Object]string{},
		used: map[string]bool{}, byKey: map[captureKey]int{}, component: name, form: f, page: key.page, all: all}
	if key.page {
		cb.notes = new([]string)
	}
	var params []string
	for _, id := range paramsOf(fd) {
		if obj := r.pkg.Info.Defs[id]; obj != nil {
			params = append(params, cb.local(obj))
			if isAttributes(obj.Type()) {
				cb.carry(obj) // the caller's, which may hold a handler
			}
		}
	}
	if f.children {
		params = append(params, "ch")
	}
	r.pf.building = append(r.pf.building, key.name)
	source := body(cb)
	r.pf.building = r.pf.building[:len(r.pf.building)-1]
	switch {
	case cb.stop != nil:
		f.stop, f.cycle = cb.stop, cb.cycle
	case len(cb.products) > 0:
		f.floats = true
	default:
		params = append(append([]string{"b"}, cb.hiddenParams(f)...), params...)
		f.source, f.warns = "() => ("+strings.Join(params, ", ")+") => "+source, cb.warns
		if cb.notes != nil {
			f.notes = *cb.notes
		}
		if key.page {
			f.pageReads = cb.readsOfForm(fd)
		}
		f.reads = r.namedReads(fd)
		for _, d := range f.deps {
			maps.Copy(f.tables, d.tables)
			f.reads = append(f.reads, d.reads...)
		}
		slices.Sort(f.reads)
		f.reads = slices.Compact(f.reads)
	}
	if !f.cycle && all == nil {
		r.pf.forms[key] = f
	}
	return f
}

// componentFunc returns the JavaScript of the reference of the form fn of
// the component whose template is h, of the file of owner, which body
// builds: the table entry of the builder's file that holds it, or its
// placeholder until the block is added to the table. A builder of a form
// records it among the form's deps instead.
func (bb *blockBuilder) componentFunc(fn string, owner *rewriter, h *parser.HTMLTemplate, at parser.Position, body func(cb *blockBuilder) string) string {
	if bb.all != nil && owner != bb.r {
		return bb.collectCall(fn, owner, h, at, body)
	}
	name := templateName(h)
	if ref, ok := bb.known(fn, owner.qualified(name)); ok {
		return bb.withHandles(ref, bb.r.copied[fn], name, at)
	}
	f := owner.formOf(formKey{fn, bb.page}, h, body, bb.all)
	return bb.withHandles(bb.withForm(f, name, owner != bb.r, at), f, name, at)
}

// known returns the reference of the form fn of the component qualified
// when the builder, or a block of its file, has it already. A builder of a
// form has none.
func (bb *blockBuilder) known(fn, qualified string) (string, bool) {
	if bb.form != nil {
		return "", false
	}
	bb.called[qualified] = true
	if ref, ok := bb.r.components[fn]; ok {
		bb.useForm(bb.r.copied[fn])
		return transpile.Quote(ref), true
	}
	if _, ok := (*bb.built)[fn]; ok {
		return placeholder(fn), true
	}
	return "", false
}

// withForm returns the reference of the form f of the component the
// template calls as name, of another file or package when other, or stops
// the builder with the form's stop.
func (bb *blockBuilder) withForm(f *componentForm, name string, other bool, at parser.Position) string {
	switch {
	case f.server != "":
		bb.fail(at, fmt.Sprintf(stopServerMarked, name, f.server))
		return ""
	case f.stop != nil && other:
		// The callee's stop, at its place in another file, under its name.
		bb.stop, bb.cycle = &blockStop{fmt.Sprintf(stopCallee, name, f.stop.what), f.stop.where}, f.cycle
		return ""
	case f.stop != nil:
		bb.stop, bb.cycle = f.stop, f.cycle
		return ""
	case f.floats:
		// The conversions would change the component's Go for every caller.
		bb.fail(at, fmt.Sprintf(stopFloatComponent, name))
		return ""
	}
	if bb.all != nil {
		return ""
	}
	if bb.form == nil {
		bb.useForm(f)
		bb.copyForm(f)
	} else if !slices.Contains(bb.form.deps, f) {
		bb.form.deps = append(bb.form.deps, f)
	}
	return placeholder(f.name)
}

// useForm records what the form f, which a block or a view renders,
// needs of other packages: the tables of theirs it refers to (uses), the
// components of theirs whose forms it is or calls (forms), and the fields
// of named structs it reads (reads).
func (bb *blockBuilder) useForm(f *componentForm) {
	for key, pkg := range f.tables {
		if pkg != filepath.Dir(bb.r.f.templPath) {
			if bb.uses == nil {
				bb.uses = map[string]bool{}
			}
			bb.uses[key] = true
		}
	}
	bb.useForms(f)
	bb.reads = append(bb.reads, f.reads...)
}

// useForms records the components of other packages whose forms f and the
// forms it calls are, by qualified name, for RegisterUses (formPrint).
func (bb *blockBuilder) useForms(f *componentForm) {
	name := strings.TrimSuffix(f.name, "#key")
	if name[:strings.LastIndex(name, ".")] != bb.r.pkgPath {
		if bb.forms == nil {
			bb.forms = map[string]bool{}
		}
		bb.forms[name] = true
	}
	for _, d := range f.deps {
		bb.useForms(d)
	}
}

// table records that the builder of a form writes a reference into the
// table key, of the builder's package.
func (bb *blockBuilder) table(ref string) {
	if bb.form != nil {
		key, _, _ := strings.Cut(ref, ".")
		bb.form.tables[key] = filepath.Dir(bb.r.f.templPath)
	}
}

// copyForm adds the form f to the functions the builder built, after the
// forms it calls that are neither there nor in the table of the builder's
// file, with their warnings and notes.
func (bb *blockBuilder) copyForm(f *componentForm) {
	refs := map[string]string{}
	for _, d := range f.deps {
		bb.called[d.name] = true
		if ref, ok := bb.r.components[d.name]; ok {
			refs[placeholder(d.name)] = transpile.Quote(ref)
		} else if _, ok := (*bb.built)[d.name]; !ok {
			bb.copyForm(d)
		}
	}
	bb.warns = append(bb.warns, f.warns...)
	if bb.notes != nil {
		for _, note := range f.notes {
			if !slices.Contains(*bb.notes, note) {
				*bb.notes = append(*bb.notes, note)
			}
		}
	}
	bb.r.copied[f.name] = f
	(*bb.built)[f.name] = &builtComponent{order: len(*bb.built), source: resolve(f.source, refs)}
}
