package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/transpile"
)

// Handles of storage signals (docs/storedstate.md): a package declares
// var Playing = rx.NewMemoryState(KEY, INITIAL) once, and a template declares
// the signal with {{ playing := Playing.Use(ctx) }}, or kit.Playing.Use(ctx)
// for a handle of another package of the module. The handle lowers to the
// direct call, Memory(ctx, KEY, INITIAL): the generator reads its
// declaration (declaring, declaredCall) and a page's view writes the
// b.stored the direct call would (pagestate.go), so whatever works for one
// works for the other. INITIAL is written from the declaring package's
// source, so it is a constant or a literal built of constants
// (constantBuilt): anything else is an error at the use. The handle itself
// is no value a template reads: read any other way it stops the page as
// any package variable does (stopPackageVar).

// storedConstructors are the constructors of package rx that make a
// handle of a storage signal, each with the direct call it lowers to;
// stateConstructors those of URL state and of a snapshot (QueryHandle,
// SnapshotHandle), which a layout and its pages share a key through.
var (
	storedConstructors = map[string]string{"NewMemoryState": "Memory", "NewLocalState": "LocalStorage", "NewSessionState": "SessionStorage", "NewBroadcastState": "Broadcast"}
	stateConstructors  = map[string]string{"NewQueryState": "Query", "NewQueryFlagState": "QueryFlag", "NewSnapshotState": "Snapshot"}
)

// handleTypes are the types of package rx whose method Use declares a
// handle's signal.
var handleTypes = []string{"StoredHandle", "QueryHandle", "SnapshotHandle"}

// The errors at a handle's use (%s its function as written, then the place
// of its declaration), and the stop of a handle the generator cannot read
// (%s its function as written).
const (
	storedKeyConst = "%s: the key of the handle at %s is not a constant string: declare the handle with a constant key"
	storedInitial  = "%s: the initial value of the handle at %s is not a constant or a literal built of constants, which a page's view writes as the server renders it: declare the handle with one, such as \"\", 0, false or []string{}, and set the value in an event handler or an Effect"
	storedTarget   = "%s: in the declaration of the handle at %s, %s"
	stateKeyRule   = "%s: the key %q of the handle at %s is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at most 32 bytes"
	stopStoredRead = "%s: the generator cannot read this handle's declaration: declare it once in this module, var NAME = rx.NewMemoryState(KEY, INITIAL) (or NewLocalState, NewSessionState, NewBroadcastState), assigned nowhere else, and write {{ x := NAME.Use(ctx) }}"
	stopStateRead  = "%s: the generator cannot read this handle's declaration: declare it once in this module, var NAME = rx.NewQueryState(KEY, INITIAL) (or NewQueryFlagState(KEY), NewSnapshotState(KEY, INITIAL)), assigned nowhere else, and write {{ x := NAME.Use(ctx) }}"
)

// storedHandle is the handle that X.Use(ctx) uses, as its declaration
// gives it: the direct call it lowers to (Memory, LocalStorage,
// SessionStorage, Broadcast, Query, QueryFlag or Snapshot), its key, the JavaScript of
// its key and initial value as a view writes a direct call's, its
// constructor's call, its function as written and the variable that
// declares it, PATH.NAME, which is its identity across packages; or the
// error at its use, or the stop of a handle the generator cannot read.
type storedHandle struct {
	name, key, keyJS, initial string
	written, handle           string
	at                        token.Pos
	err, stop                 string
}

// useType returns the type of package rx whose method Use x calls
// (handleTypes), or "".
func useType(info *types.Info, x ast.Expr) string {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok {
		return ""
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	s := info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || s.Obj().Name() != "Use" {
		return ""
	}
	for _, name := range handleTypes {
		if isNamed(s.Recv(), rxPath, name) {
			return name
		}
	}
	return ""
}

// isStoredUse reports whether x calls the method Use of a handle of a
// storage signal, rx.StoredHandle.
func isStoredUse(info *types.Info, x ast.Expr) bool { return useType(info, x) == "StoredHandle" }

// storedUse returns the handle of a storage signal x uses, or nil when x
// calls no Use of one; stateUse the handle of URL state or a snapshot.
func (r *rewriter) storedUse(x ast.Expr) *storedHandle { return r.handleUse(x, "StoredHandle") }

func (r *rewriter) stateUse(x ast.Expr) *storedHandle {
	return r.handleUse(x, "QueryHandle", "SnapshotHandle")
}

// handleUse returns the handle x uses when its type is one of kinds (any
// handle for none), or nil.
func (r *rewriter) handleUse(x ast.Expr, kinds ...string) *storedHandle {
	kind := useType(r.pkg.Info, x)
	if kind == "" || len(kinds) > 0 && !slices.Contains(kinds, kind) {
		return nil
	}
	call := ast.Unparen(x).(*ast.CallExpr)
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	written := types.ExprString(sel)
	stop, ctors := stopStoredRead, storedConstructors
	if kind != "StoredHandle" {
		stop, ctors = stopStateRead, stateConstructors
	}
	h := &storedHandle{stop: fmt.Sprintf(stop, written), written: written}
	var v *types.Var
	switch x := ast.Unparen(sel.X).(type) {
	case *ast.Ident:
		v, _ = r.pkg.Info.Uses[x].(*types.Var)
	case *ast.SelectorExpr:
		v, _ = r.pkg.Info.Uses[x.Sel].(*types.Var)
	}
	if v == nil || !packageLevel(v) {
		return h
	}
	site, w := r.declaring(v)
	if w == nil {
		return h
	}
	ctor := site.declaredCall(w)
	if ctor == nil || !isFuncCall(site.info, ctor, rxPath, slices.Collect(maps.Keys(ctors))...) {
		return h
	}
	h.name = ctors[funcOf(site.info, ctor).Name()]
	args := 2
	if h.name == "QueryFlag" {
		args = 1
	}
	if len(ctor.Args) != args {
		return h
	}
	h.stop, h.at, h.handle = "", ctor.Pos(), v.Pkg().Path()+"."+v.Name()
	place := r.placeOf(ctor.Pos())
	var ok bool
	if h.key, ok = constString(site.info, ctor.Args[0]); !ok {
		h.err = fmt.Sprintf(storedKeyConst, written, place)
		return h
	}
	for i, x := range ctor.Args { // a view writes their values
		if msg := r.targetConstantOnly(site, x, []string{"a key", "a value"}[i]); msg != "" {
			h.err = fmt.Sprintf(storedTarget, written, place, msg)
			return h
		}
	}
	switch {
	case kind == "StoredHandle":
		h.err = storageKeyError(fmt.Sprintf("%s: the key %q of the handle at %s", written, h.key, place), h.key)
	case !render.ValidStateKey(h.key):
		h.err = fmt.Sprintf(stateKeyRule, written, h.key, place)
	}
	if h.err != "" {
		return h
	}
	h.keyJS, _ = constantJS(r.pkg.Fset, site, ctor.Args[0])
	if h.name == "QueryFlag" {
		h.initial = "(false)"
		return h
	}
	initial, ok := constantJS(r.pkg.Fset, site, ctor.Args[1])
	if !ok {
		h.err = fmt.Sprintf(storedInitial, written, place)
	}
	h.initial = initial
	return h
}

// storageKeyError returns the error of key, a constant, by the storage key
// rule (render.ValidStorageKey), naming the part of it that breaks the rule,
// with subject naming the key; "" for a key the rule accepts.
func storageKeyError(subject, key string) string {
	if render.ValidStorageKey(key) {
		return ""
	}
	first, _ := utf8.DecodeRuneInString(key)
	outside := strings.IndexFunc(key, func(r rune) bool {
		return !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || strings.ContainsRune("._-:", r))
	})
	var part string
	switch {
	case key == "":
		part = "it is empty"
	case len(key) > 64:
		part = fmt.Sprintf("it is %d bytes long", len(key))
	case !('a' <= first && first <= 'z' || 'A' <= first && first <= 'Z'):
		part = fmt.Sprintf("it starts with %q", string(first))
	case outside >= 0:
		r, _ := utf8.DecodeRuneInString(key[outside:])
		part = fmt.Sprintf("it holds %q", string(r))
	default:
		part = fmt.Sprintf("it starts with %q", key[:len("templstack")])
	}
	return subject + " is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack: " + part
}

// storedDeclaration writes the declaration of obj that h lowers to, as
// pageSignal writes the direct call's, or stops: a handle the generator
// cannot read, or used inside a block. call is the Use call, at its place
// in the template.
func (bb *blockBuilder) storedDeclaration(obj types.Object, h *storedHandle, call *ast.CallExpr, at parser.Position) {
	switch {
	case h.stop != "" || h.err != "":
		bb.fail(at, h.stop+h.err)
		return
	case !bb.page:
		bb.fail(at, fmt.Sprintf(stopDeclaredBlock, h.name))
		return
	}
	bb.allow("stored")
	typ := transpile.Quote(signalType(bb.r.pkg.Info.TypeOf(call)))
	bb.line("const " + bb.local(obj) + " = b.stored(" + storageKinds[h.name] + ", " + h.keyJS + ", " + typ + ", " + h.initial + ");")
}

// valueJS returns the JavaScript of the value of the page-level
// declaration of obj (value): a handle's initial, from its declaration, and
// a Leader's.
func (a *readArgs) valueJS(obj types.Object) (string, string) {
	if h := a.bb.r.handleUse(a.decls[obj].Rhs[0]); h != nil {
		return h.initial, h.stop + h.err
	}
	if rxCall(a.bb.r.pkg.Info, a.decls[obj].Rhs[0]) == "Leader" {
		return leaderInitial, ""
	}
	return a.js(obj.Name(), a.value(obj))
}

// constantBuilt reports whether x is a constant, or a literal built of
// constants: no variable but a struct's field name, no call but a
// conversion, no function literal.
func constantBuilt(info *types.Info, x ast.Expr) bool {
	ok := true
	ast.Inspect(x, func(n ast.Node) bool {
		if e, isExpr := n.(ast.Expr); !ok || isExpr && info.Types[e].Value != nil {
			return false
		}
		switch n := n.(type) {
		case *ast.Ident:
			switch obj := info.Uses[n].(type) {
			case *types.Var:
				ok = obj.IsField()
			case *types.Func, *types.Builtin:
				ok = false
			}
		case *ast.CallExpr:
			ok = info.Types[n.Fun].IsType()
		case *ast.FuncLit:
			ok = false
		}
		return ok
	})
	return ok
}

// constantJS returns the JavaScript of x, an expression of the package of
// site, as a view writes it: a constant or a literal built of constants,
// which captures nothing; false for any other expression.
func constantJS(fset *token.FileSet, site declSite, x ast.Expr) (string, bool) {
	if !constantBuilt(site.info, x) {
		return "", false
	}
	js, err := transpile.Expr(fset, site.info, site.files, x)
	body, ok := strings.CutPrefix(js.Source, "() => ")
	if err != nil || len(js.Captures) > 0 || !ok || strings.HasPrefix(body, "{") {
		return "", false
	}
	return "(" + body + ")", true
}

// placeOf returns the position pos as errors name another place: its path
// under the module's root, its line and its column; the template's for the
// file's generated Go.
func (r *rewriter) placeOf(pos token.Pos) string {
	p := r.pkg.Fset.Position(pos)
	at := Error{File: p.Filename, Line: p.Line, Column: p.Column}
	if filepath.Base(p.Filename) == r.f.goName {
		if e := r.f.errorAt(p, ""); e.Line > 0 {
			at = e
		}
	}
	return fromModuleRoot(at)
}

// The agreement of the declarations of one key. Every declaration of a
// storage key in a document must agree on the type and the initial value:
// a render that declares two that do not panics, but two pages that do not
// meet in a render are seen by no one. The generator compares, across the
// packages of a run in one module, each declaration whose key and initial
// value are constants with the first of its kind and key; a handle's is
// the reference once one is seen.

// storedDisagree: the direct call it lowers to (Memory, LocalStorage,
// SessionStorage, Broadcast), the key, the place of the declaration it disagrees with.
const storedDisagree = "%s key %q declared here with another type or initial value than at %s; every declaration of a key must agree, in every page of the module"

// storedDecl is a declaration of a storage key: its type and initial value
// (signalType, then constantJS), the import path of its package, whether a
// handle declares it, and its place.
type storedDecl struct {
	sig, pkg string
	handle   bool
	at       string
}

// agreementChecked reports whether two declarations of one key that
// disagree are an error at generation: when a handle declares either one.
// Two direct calls that disagree are left to the render that declares both,
// as before handles: returning true here checks them too, across the
// module's pages.
func agreementChecked(first, later storedDecl) bool { return first.handle || later.handle }

// storedAgreement returns the errors of the handles that rs, the rewriters
// of the package pkgPath of the module at root, use, and of the
// declarations of a key there that disagree with an earlier one of the
// run (g.stored), which it records, after forgetting the package's own of
// an earlier generation.
func (g *Generator) storedAgreement(root, pkgPath string, rs []*rewriter) ErrorList {
	maps.DeleteFunc(g.stored, func(_ string, d storedDecl) bool { return d.pkg == pkgPath })
	var errs ErrorList
	for _, r := range rs {
		if r.ast == nil {
			continue
		}
		ast.Inspect(r.ast, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			d := storedDecl{pkg: pkgPath}
			var name, key, initial string
			if h := r.storedUse(call); h != nil {
				if h.err != "" {
					errs = append(errs, r.f.errorAt(r.pkg.Fset.Position(call.Pos()), h.err))
				}
				if h.err != "" || h.stop != "" {
					return true
				}
				name, key, initial, d.handle, d.at = h.name, h.key, h.initial, true, r.placeOf(h.at)
			} else if fn := funcOf(r.pkg.Info, call); fn != nil && isRxFunc(fn) && storageKinds[fn.Name()] != "" && len(call.Args) == 3 {
				var constKey bool
				key, constKey = r.constString(call.Args[1])
				if initial, ok = constantJS(r.pkg.Fset, declSite{r.pkg.Info, r.pkg.Files}, call.Args[2]); !ok || !constKey {
					return true
				}
				name, d.at = fn.Name(), r.placeOf(call.Pos())
			} else {
				return true
			}
			d.sig = signalType(r.pkg.Info.TypeOf(call)) + " " + initial
			id := root + " " + storageKinds[name] + " " + key
			first, seen := g.stored[id]
			if seen && first.sig != d.sig && agreementChecked(first, d) {
				errs = append(errs, r.f.errorAt(r.pkg.Fset.Position(call.Pos()), fmt.Sprintf(storedDisagree, name, key, first.at)))
			}
			if !seen || d.handle && !first.handle {
				g.stored[id] = d
			}
			return true
		})
	}
	return errs
}
