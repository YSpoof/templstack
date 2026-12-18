package templgen

import (
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Handles in component forms (componentform.go): a component that reads a
// procedure, a stream, a form, a resource or a shard (shardhandles.go) its
// own package declares as a package variable, or one another package
// exports (foreignhandles.go), takes it as a hidden parameter of its form,
// after b,
//
//	() => (b, v_save, v_label) => { ... }
//
// which every caller passes after the form's reference, as a page's view
// passes the handles it reads: b.component(REF, c1, ARG...). A block or a
// view of the component's package captures the variable by its name; one of
// another package by the registry the component's package fills from init
// (RegisterHandles in templstack_forms_templ.go), as
// templstackui.Handle("PKGPATH.name"), so that an unexported handle needs no
// import. A form that calls such a form takes its handles in turn. A
// handle's name is public already: procedures, streams, forms and resources
// are endpoints. A form a component reads reaches a view's handles, so the
// view navigation is answered only where the form's package placed it, as
// for a form the page reads itself (ui/formview.go). A component of a package behind middleware that guards code
// stays refused where the guard does not run: by the tables its markers
// are entries of, and by the handles of its package it reads (guardStop).

// The phrases of the handles of forms.
const (
	stopHandleShadowed = "calls %s, which reads %s, a handle its package declares, which a variable of the same name hides here: rename one of them"
	navFormResource    = "renders a component that reads %s, a resource of its package, which only rendering finds"
)

// formHandle is a handle a form reads from outside its parameters: the
// import path of its package, its variable's name, its type descriptor,
// its package's directory, and for a shard the name its declaration gives
// it (shardhandles.go); strings, which cross from one package to another.
type formHandle struct{ pkg, name, typ, dir, shard string }

// qualified returns the handle's name as the registry holds it.
func (h formHandle) qualified() string { return h.pkg + "." + h.name }

// heldHandle reports whether a value of type t is a handle a view holds: a
// procedure, a stream, a form, a resource or a shard.
func heldHandle(t types.Type) bool {
	return isNamed(t, uiPath, "Proc0", "Proc1", "Proc2", "Proc3", "Stream0", "Stream1", "Stream2", "Stream3", "Form") || isShard(t) ||
		transpile.IsResource(t)
}

// packageLevel reports whether v is a variable declared at the level of
// its package.
func packageLevel(v *types.Var) bool {
	return v.Pkg() != nil && v.Pkg().Scope().Lookup(v.Name()) == v
}

// formHandleOf returns the hidden parameter of the form being built that
// holds the handle key reads at pos, recording the handle; false when key
// is no handle of the form's package read whole, nor one a form it calls
// reads.
func (bb *blockBuilder) formHandleOf(key captureKey, pos token.Pos) (string, bool) {
	v, ok := key.root.(*types.Var)
	if !ok || key.path != "" {
		return "", false
	}
	h, foreign := bb.r.handleVars[v]
	read := v // the variable the template reads
	switch held := packageLevel(v) && heldHandle(v.Type()); {
	case foreign:
	case held && v.Pkg() != bb.r.pkg.Types && v.Exported():
		// Another package's exported handle (foreignhandles.go): the form
		// holds it as the variable that stands for it, which its callers
		// pass.
		h = formHandle{v.Pkg().Path(), v.Name(), transpile.Descriptor(v.Type()), "", ""}
		v, _ = bb.r.handleVar(h)
	case !held || v.Pkg() != bb.r.pkg.Types:
		return "", false
	default:
		h = formHandle{bb.r.pkgPath, v.Name(), transpile.Descriptor(v.Type()), filepath.Dir(bb.r.f.templPath), ""}
		if isShard(v.Type()) {
			if h.shard = bb.r.shardName(v); h.shard == "" {
				bb.failAs(pos, fmt.Sprintf(stopShardHeld, v.Name(), v.Name()), "")
			}
		}
	}
	bb.allow("formHandle")
	bb.form.handles = append(bb.form.handles, h)
	name := bb.local(v)
	bb.locals[read] = name
	return name, true
}

// hiddenParams returns the names of the hidden parameters of the form the
// builder built, in the order of f.handles.
func (bb *blockBuilder) hiddenParams(f *componentForm) []string {
	names := make([]string, len(f.handles))
	for i, h := range f.handles {
		v, _ := bb.r.handleVar(h)
		names[i] = bb.locals[v]
	}
	return names
}

// withHandles returns ref, the reference of the form f the template calls
// as name at at, followed by the handles f reads, as the builder holds
// them: its captures, or for a form its own hidden parameters.
func (bb *blockBuilder) withHandles(ref string, f *componentForm, name string, at parser.Position) string {
	if ref == "" || f == nil || len(f.handles) == 0 {
		return ref
	}
	args := []string{ref}
	for _, h := range f.handles {
		v, text := bb.r.handleVar(h)
		if bb.form == nil && h.pkg == bb.r.pkgPath && bb.shadowed(v) {
			bb.fail(at, fmt.Sprintf(stopHandleShadowed, name, h.name))
			return ref
		}
		if _, ok := bb.readForms[f.name]; h.typ == "q" && !ok {
			if bb.readForms == nil {
				bb.readForms = map[string]formRead{}
			}
			bb.readForms[f.name] = formRead{h.name, bb.r.place(at)}
		}
		args = append(args, bb.captureOf(captureKey{v, ""}, text, h.typ, v.Type(), token.NoPos))
	}
	return strings.Join(args, ", ")
}

// handleVar returns the variable of h as the file's package sees it and
// the Go that names it there: the package variable itself, or for one of
// another package a variable that stands for it, named through the
// registry, or for an exported one through an import of its package
// (foreignhandles.go).
func (r *rewriter) handleVar(h formHandle) (*types.Var, string) {
	if h.pkg == r.pkgPath {
		v, _ := r.pkg.Types.Scope().Lookup(h.name).(*types.Var)
		return v, h.name
	}
	text := "templstackui.Handle(" + strconv.Quote(h.qualified()) + ")"
	if token.IsExported(h.name) {
		text = r.handleImport(h.pkg) + "." + h.name
	}
	for v, have := range r.handleVars {
		if have == h {
			return v, text
		}
	}
	if r.handleVars == nil {
		r.handleVars = map[*types.Var]formHandle{}
	}
	v := types.NewVar(token.NoPos, nil, h.name, types.Universe.Lookup("any").Type())
	r.handleVars[v] = h
	return v, text
}

// shadowed reports whether the name of v, a package variable, names
// something else where the builder's Go passes its captures: before the
// block's statement, or at the start of the page's function.
func (bb *blockBuilder) shadowed(v *types.Var) bool {
	scope := bb.r.pkg.Types.Scope().Innermost(bb.start)
	if scope == nil {
		return false
	}
	_, obj := scope.LookupParent(v.Name(), bb.start)
	return obj != v
}

// formRead is a resource a form reads as a handle of its package, and the
// place of the form's first call: a view lists the form's reads only where
// the reads analysis finds the call (componentreads.go).
type formRead struct{ handle, at string }

// handlesRegistration returns the lines of FormsFile that register the
// handles of their own package that the forms of its components, named
// qualified, read, or "".
func (g *Generator) handlesRegistration(qualified []string) string {
	var names []string
	for _, q := range qualified {
		pkg := q[:strings.LastIndex(q, ".")]
		for _, f := range g.formsOf(q) {
			if f == nil || f.stop != nil || f.floats {
				continue
			}
			for _, h := range f.handles {
				if entry := "\t\t" + strconv.Quote(h.qualified()) + ": &" + h.name + ",\n"; h.pkg == pkg && !slices.Contains(names, entry) {
					names = append(names, entry)
				}
			}
		}
	}
	if len(names) == 0 {
		return ""
	}
	slices.Sort(names)
	return "\ttemplstackui.RegisterHandles(map[string]any{\n" + strings.Join(names, "") + "\t})\n"
}
