package templgen

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

const rxPath = "github.com/yspoof/templstack/rx"

// refPath is the package of the generated forms, which generated code
// imports as refAlias: a local name of the template cannot hide it.
const (
	refPath  = "github.com/yspoof/templstack/rx/ref"
	refAlias = "templstackref"
)

// marker describes one marker function of package rx.
type marker struct {
	kind  kind
	event string // the event of a standard function of package on
	// target is the target the event of a standard function of package on
	// fires at (zero for an element event), or the target of on.Window and
	// on.Document.
	target target
	form   string // the generated form of Bind, BindGroup, BindAt and BindField; the function of a trigger
}

type kind int

const (
	textKind    kind = iota // Text(expr)
	attrKind                // Attr(name, expr)
	attrsKind               // Attrs(name, expr, ...)
	onKind                  // On(event, handler)
	wrapKind                // on.Window(handler), on.Document(handler)
	derivedKind             // Derived(ctx, expr)
	effectKind              // Effect(expr, func(v T) { ... })
	classKind               // Class(static, name, cond, ...)
	styleKind               // Style(static, property, value, ...)
	bindKind                // Bind(signal), BindGroup(signal, value), BindAt(rows, key, field), BindField(s, field)
	triggerKind             // on.Visible, on.SizeChange, on.Interval, on.Leave, on.Mount
	leaveKind               // ConfirmLeave(condition, message)
	keepKind                // Keep(names...)
	optionKind              // OptionValue(v)
)

var markers = map[string]marker{
	"Text":      {kind: textKind},
	"Attr":      {kind: attrKind},
	"Attrs":     {kind: attrsKind},
	"Derived":   {kind: derivedKind},
	"Effect":    {kind: effectKind},
	"Class":     {kind: classKind},
	"Style":     {kind: styleKind},
	"Bind":      {kind: bindKind, form: "BindRef"},
	"BindGroup": {kind: bindKind, form: "BindGroupRef"},
	"BindAt":    {kind: bindKind, form: "BindAtRef"},
	"BindField": {kind: bindKind, form: "BindFieldRef"},

	// The page's leave guard (leave.go).
	"ConfirmLeave": {kind: leaveKind},

	// The visitor's version of an element (keep.go).
	"Keep": {kind: keepKind},

	// An option of a bound select (boundselect.go).
	"OptionValue": {kind: optionKind, form: "OptionValueRef"},
}

// edit replaces src[start:end] with text.
type edit struct {
	start, end int
	text       string
}

// rewriter rewrites the marker calls of one generated file.
type rewriter struct {
	f     *file
	pkg   *gosrc.Package
	ast   *ast.File
	tf    *token.File
	key   string
	where func(token.Pos) string // places
	table []string
	// types are the capture types of each table entry, each as an element
	// of a [][]string literal.
	types []string
	errs  ErrorList
	warns ErrorList
	// texts are the variables that hold a reactive text.
	texts map[types.Object]bool
	// markers are the template positions of the marker calls.
	markers map[position]bool
	// removed are the identifiers that the rewrite takes out: the names of
	// the rewritten marker calls and their qualifiers.
	removed map[*ast.Ident]bool
	// forms are the edits of the calls of ui.Form's Attrs, Error and
	// Values (forms.go), which text applies inside what it copies.
	forms []edit
	// fields are what each f.Field(path) writes, and quiet the
	// f.ErrorFor(path) beside a role or aria-live (formEdits), for the
	// blocks' builder (blockform.go).
	fields map[*ast.CallExpr]fieldSpread
	quiet  map[*ast.CallExpr]bool
	// args maps each call argument, without parentheses, to its call.
	args map[ast.Expr]*ast.CallExpr
	// nested are the marker calls rewritten, for the blocks' builder
	// (blockmarkers.go); current is the one being rewritten; components are
	// the references of the components' functions blocks call.
	nested     map[*ast.CallExpr]*nestedMarker
	current    *nestedMarker
	components map[string]string
	// exprs are the expressions of the generated Go by template position
	// (goExprAt).
	exprs map[position][]ast.Expr
	// decls are the function declarations of the package (funcDecl).
	decls map[*types.Func]*ast.FuncDecl
	// consumers are the edits that make each read of a resource a
	// consumer's (resourceReads); reads are those of them in blocks;
	// followed are the offsets of the contexts of the reads made a
	// consumer's.
	consumers, reads []edit
	followed         map[int]bool
	// lateRows are the handlers' writes after a wait (rowstate.go), judged
	// once the blocks are built; built are the statements of those blocks.
	lateRows []transpile.LateWrite
	built    []ast.Stmt
	// pageBlocks are the candidates' blocks, built or stopped, for the
	// pages' views (pageview.go); views are the views the file registers.
	pageBlocks map[parser.Node]*pageBlock
	views      []pageView
	// pkgPath is the package's import path; pf is what the rewriters of the
	// package's files share (componentform.go).
	pkgPath string
	pf      *packageForms
	// edits are the file's edits so far, formCalls those of the calls of
	// ui.Form's methods (formEdits); clean tells that the markers were
	// rewritten without an error, so that blocks and views are built
	// (phases.go).
	edits, formCalls []edit
	clean            bool
	// copied are the forms the file's blocks and views copied, by name;
	// uses are the tables of other packages each block of the file uses,
	// by its entry, and fileUses those of its blocks and views, with the
	// components of other packages whose forms they copied, by qualified
	// name (foreign.go).
	copied   map[string]*componentForm
	uses     map[int][]string
	fileUses map[string]bool
	// writes are the variables the file's Go assigns after declaring them,
	// which a block declares with let (binding).
	writes map[types.Object]bool
	// unrendered are the functions templ writes for children whose callee
	// never renders them (blockchildren.go): what they read is not shown.
	unrendered map[ast.Node]bool
	// handleVars are the variables that stand for the handles of other
	// packages that forms read (formhandles.go).
	handleVars map[*types.Var]formHandle
	// handleImports are the names under which the generated code imports
	// the packages of the exported handles it passes, by import path
	// (foreignhandles.go).
	handleImports map[string]string
	// filesInit is the file's init that registers the files of sets its
	// browser code names (fileurls.go); passwordsInit the one that
	// registers the fields its templates write as password inputs
	// (passwords.go).
	filesInit, passwordsInit string
	// withheld are the notes of the file's inputs that withhold their
	// form's values (literalpasswords.go).
	withheld ErrorList
}

// newRewriter returns the rewriter of the file f, of the package pkg whose
// files share pf, with its marker calls rewritten: the first phase of the
// rewrite (phases.go).
func (f *file) newRewriter(pkg *gosrc.Package, pkgPath, key string, where func(token.Pos) string, pf *packageForms) *rewriter {
	r := &rewriter{f: f, pkg: pkg, key: key, where: where, pageBlocks: map[parser.Node]*pageBlock{}, pkgPath: pkgPath, pf: pf,
		copied: map[string]*componentForm{}, uses: map[int][]string{}, fileUses: map[string]bool{}}
	f.verdicts, f.views = nil, nil
	var err *Error
	if r.ast, r.tf, err = f.syntax(pkg); err != nil {
		r.errs = ErrorList{*err}
		return r
	}
	for _, n := range f.t.Nodes {
		if h, ok := n.(*parser.HTMLTemplate); ok && templateName(h) != "" {
			pf.owners[templateName(h)] = r
		}
	}
	r.texts, r.markers, r.removed = textValues(r.ast, pkg.Info), map[position]bool{}, map[*ast.Ident]bool{}
	r.args = callArgs(r.ast)
	r.nested, r.components = map[*ast.CallExpr]*nestedMarker{}, map[string]string{}
	for _, spec := range r.ast.Imports {
		if p, _ := strconv.Unquote(spec.Path.Value); p == onPath && spec.Name != nil && spec.Name.Name == "." {
			r.errorAt(spec.Pos(), `import github.com/yspoof/templstack/on by its name, not with a dot: as bare names its functions Click, Input, Change, ... would meet the names of this package; write import "github.com/yspoof/templstack/on" and on.Click(...)`)
		}
	}
	r.formCalls = r.formEdits()
	r.consumers = r.resourceReads()
	var edits []edit
	ast.Inspect(r.ast, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			id, _, typeArgs := callee(f.src, r.tf, n.Fun)
			m, ok := r.marker(id)
			if !ok {
				return true
			}
			r.markers[r.source(n.Pos())] = true
			r.current = &nestedMarker{m: m}
			text, ok := r.call(typeArgs, m, n)
			r.current.text, r.nested[n], r.current = text, r.current, nil
			if ok {
				edits = append(edits, edit{r.offset(n.Pos()), r.offset(n.End()), text})
				// The arguments' text stays in the generated form; the
				// marker's name and its qualifier do not.
				r.remove(id, n.Fun)
			}
			return false
		case *ast.Ident:
			r.usedAsValue(n)
		}
		return true
	})
	r.edits = edits
	// A block is built from the rewritten markers of its body. Once a marker
	// failed (an effect whose value reads no state, say) the file is not
	// generated, so no block is built from what that marker lacks.
	r.derivedWaits()
	r.clean = len(r.errs) == 0
	return r
}

// remove records that the rewrite takes out the identifier id of a marker
// call's function fun, and its qualifier.
func (r *rewriter) remove(id *ast.Ident, fun ast.Expr) {
	r.removed[id] = true
	fun, _, _ = genericFun(fun)
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if x, ok := sel.X.(*ast.Ident); ok {
			r.removed[x] = true
		}
	}
}

// usedAsValue reports an identifier outside the function of a marker call
// that the rewrite cannot follow: every call of a marker is handled before,
// so a marker here is used as a value; and a variable that holds a reactive
// text, rendered where one cannot stand.
func (r *rewriter) usedAsValue(n *ast.Ident) {
	if fn, ok := r.pkg.Info.Uses[n].(*types.Func); ok && isRxFunc(fn) {
		if _, ok := markers[fn.Name()]; ok {
			r.errorAt(n.Pos(), fn.Name()+" of github.com/yspoof/templstack/rx can only be called, with its arguments in the call; it cannot be used as a value")
		}
	} else if ok && isOnFunc(fn) && optionFuncs[fn.Name()] != "" || r.optionVar(n) != nil {
		r.errorAt(n.Pos(), optionsRule+", as on.Click(func() { ... }, on.Prevent)")
	} else if ok && isOnFunc(fn) {
		r.errorAt(n.Pos(), "on."+fn.Name()+" can only be called, spread on an element as <button { on.Click(...)... }>; it cannot be used as a value")
	}
	if r.texts[r.pkg.Info.Uses[n]] {
		if parent := r.f.texts[r.source(n.Pos())]; textPlaces[parent] != "" {
			r.errorAt(n.Pos(), "this holds a reactive text or an effect, which cannot stand "+textPlaces[parent])
		}
	}
}

// marker reports whether id names a marker of package rx.
func (r *rewriter) marker(id *ast.Ident) (marker, bool) { return markerOf(r.pkg.Info, id) }

// markerOf reports whether id, which may be nil, names a marker of package
// rx or on.
func markerOf(info *types.Info, id *ast.Ident) (marker, bool) {
	fn, ok := info.Uses[id].(*types.Func)
	if ok && isOnFunc(fn) {
		switch fn.Name() {
		case "Window":
			return marker{kind: wrapKind, target: onWindow}, true
		case "Document":
			return marker{kind: wrapKind, target: onDocument}, true
		}
		if optionFuncs[fn.Name()] != "" {
			return marker{}, false
		}
		if triggers[fn.Name()] != "" {
			return marker{kind: triggerKind, form: fn.Name()}, true
		}
		event, home, _ := eventOf(fn.Name())
		return marker{kind: onKind, event: event, target: home}, true
	}
	if !ok || !isRxFunc(fn) {
		return marker{}, false
	}
	m, ok := markers[fn.Name()]
	return m, ok
}

// onPath is the package of the event handlers.
const onPath = "github.com/yspoof/templstack/on"

// isOnFunc reports whether fn is a function of package on.
func isOnFunc(fn *types.Func) bool { return isFuncOf(fn, onPath) }

// isFuncOf reports whether fn, which may be nil, is a function of the
// package path.
func isFuncOf(fn *types.Func, path string) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == path && fn.Signature().Recv() == nil
}

// callee returns the function identifier of a call's function fun, as
// written in src: Text, rx.Text, (rx.Text) or rx.Text[int], with the
// qualifier ("rx.", or "" for a dot import) and the type arguments
// ("[int]", or ""). The generated form keeps the type arguments; the
// qualifier is returned but no caller uses it. Without src, the type
// arguments are not returned.
func callee(src []byte, tf *token.File, fun ast.Expr) (id *ast.Ident, prefix, typeArgs string) {
	fun, lbrack, rbrack := genericFun(fun)
	if lbrack.IsValid() && src != nil {
		typeArgs = string(src[tf.Offset(lbrack) : tf.Offset(rbrack)+1])
	}
	switch x := fun.(type) {
	case *ast.Ident:
		return x, "", typeArgs
	case *ast.SelectorExpr:
		if pkg, ok := x.X.(*ast.Ident); ok {
			return x.Sel, pkg.Name + ".", typeArgs
		}
	}
	return nil, "", ""
}

// genericFun returns a call's function fun without its parentheses and
// type arguments, and the brackets of the type arguments when it has any.
func genericFun(fun ast.Expr) (generic ast.Expr, lbrack, rbrack token.Pos) {
	switch x := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return ast.Unparen(x.X), x.Lbrack, x.Rbrack
	case *ast.IndexListExpr:
		return ast.Unparen(x.X), x.Lbrack, x.Rbrack
	}
	return ast.Unparen(fun), token.NoPos, token.NoPos
}

// isRxFunc reports whether fn is a function of package rx.
func isRxFunc(fn *types.Func) bool { return isFuncOf(fn, rxPath) }

// rxCall returns the name of the function of package rx that x calls, or
// "".
func rxCall(info *types.Info, x ast.Expr) string {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok {
		return ""
	}
	id, _, _ := callee(nil, nil, call.Fun)
	if fn, ok := info.Uses[id].(*types.Func); ok && isRxFunc(fn) {
		return fn.Name()
	}
	return ""
}

func (r *rewriter) offset(p token.Pos) int { return r.tf.Offset(p) }

func (r *rewriter) text(n ast.Node) string {
	return r.withForms(r.offset(n.Pos()), r.offset(n.End()))
}

// source returns the template position of p, or an impossible position.
func (r *rewriter) source(p token.Pos) position {
	pos, ok := r.f.sourcePosition(r.pkg.Fset.Position(p))
	if !ok {
		return position{^uint32(0), ^uint32(0)}
	}
	return pos
}

// spread returns the element n is spread directly into, or nil when n is
// not a spread attribute of an element.
func (r *rewriter) spread(n ast.Node) *element {
	return r.f.spreads[r.source(n.Pos())]
}

// forwarded follows the placement errors of handlers, triggers and refs.
const forwarded = ", or passed to a component as an argument"

// placed reports whether n stands where a handler, a trigger or a ref's
// Attr may: spread directly into an element, or forwarded to a component
// that spreads it on its own element, as a direct argument of the
// component's call, @Button(on.Click(...)), or of a Join that is spread
// directly or is such an argument, @Dialog(Join(dlg.Attr(), on.Close(...))).
func (r *rewriter) placed(n ast.Expr) bool {
	if join := r.args[n]; join != nil && rxCall(r.pkg.Info, join) == "Join" {
		n = join
	}
	return r.spread(n) != nil || r.forwardedArg(n)
}

// forwardedArg reports whether n is a direct argument of a component call:
// the call an @ expression starts with, when it is no marker (@Text,
// @Effect).
func (r *rewriter) forwardedArg(n ast.Expr) bool {
	call := r.args[n]
	if call == nil {
		return false
	}
	if _, ok := r.f.texts[r.source(call.Pos())]; !ok {
		return false
	}
	id, _, _ := callee(nil, nil, call.Fun)
	_, marker := r.marker(id)
	return !marker
}

// callArgs maps each argument of a call in f, without parentheses, to the
// call.
func callArgs(f *ast.File) map[ast.Expr]*ast.CallExpr {
	args := map[ast.Expr]*ast.CallExpr{}
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			for _, a := range call.Args {
				args[ast.Unparen(a)] = call
			}
		}
		return true
	})
	return args
}

func (r *rewriter) errorAt(p token.Pos, msg string) {
	r.errs = append(r.errs, r.f.errorAt(r.pkg.Fset.Position(p), msg))
}

func (r *rewriter) warnAt(p token.Pos, msg string) {
	r.warns = append(r.warns, r.f.errorAt(r.pkg.Fset.Position(p), msg))
}

// apply returns src with the edits made. Edits must not overlap; edits at
// one offset are applied in their order.
func apply(src []byte, edits []edit) []byte {
	slices.SortStableFunc(edits, func(a, b edit) int { return cmp.Compare(a.start, b.start) })
	var out []byte
	last := 0
	for _, e := range edits {
		out = append(append(out, src[last:e.start]...), e.text...)
		last = e.end
	}
	return append(out, src[last:]...)
}

// isScalar reports whether t has a text form: bool, string, int or float64,
// the scalars of the wire format, or a type based on one.
func isScalar(t types.Type) bool {
	if t == nil {
		return false
	}
	basic, ok := t.Underlying().(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.Bool, types.String, types.Int, types.Float64,
		types.UntypedBool, types.UntypedString, types.UntypedInt, types.UntypedFloat:
		return true
	}
	return false
}
