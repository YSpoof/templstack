package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// What a block publishes: every value it captures travels in its start
// comment, whole. A value in state is in the page by the author's
// declaration; any other value is the author's data, of which only what the
// block shows was public before. So a block stops when a capture that is not
// state holds, at any depth, a struct with an exported field that the block
// never reads. Only a field selector reads a field: x.F in the block's Go, in
// the Go of the components it calls, in any file of the package, and in the
// bodies of the functions of the package they call, followed through their
// calls. A struct used whole
// reads every field only when the block's own value is handed: an argument
// of a call that is not a builtin or a conversion, inside a function literal
// passed to a handler or effect marker, that is a capture of the block that
// is not state, through parentheses, indexes, slices and fields, or a range
// variable or local alias bound from one: the author's explicit act of
// handing the value to state or to the server. A call's result, a state
// value or a parameter hands nothing. Reads are counted per field of a
// struct type, not per value, so a value handed marks its type's fields as
// shown for every capture of that type.

// stopUnread is the construct of a capture with fields the block does not
// show; %s are the capture, "field" or "fields", and the list of fields.
const stopUnread = "reads %s, whose %s %s the block does not show; they would be written into the page: " +
	"range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static"

// unreadStop returns what stops the block of stmt, whose builder is bb,
// for a capture with fields it does not show, or nil.
func (bb *blockBuilder) unreadStop(stmt ast.Node) *blockStop {
	spans := []ast.Node{stmt}
	for _, file := range bb.r.pkg.Files {
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && bb.called[bb.r.qualified(f.Name.Name)] {
				spans = append(spans, f)
			}
		}
	}
	captured := map[captureKey]bool{}
	for key, n := range bb.byKey {
		if !strings.HasPrefix(bb.captures[n].typ, "s") {
			captured[key] = true
		}
	}
	var u *fieldUse
	for _, c := range bb.captures {
		if strings.HasPrefix(c.typ, "s") || !strings.Contains(c.typ, "{") {
			continue // state, or no struct
		}
		if u == nil {
			u = bb.r.fieldUses(spans, captured, nil, false)
			for _, name := range bb.reads {
				u.named[name] = true
			}
		}
		if unread := u.unread(c.goType); len(unread) > 0 {
			noun, _, list := unreadList(unread) // resourcefields.go
			return &blockStop{fmt.Sprintf(stopUnread, c.expr, noun, list), bb.r.where(c.at)}
		}
	}
	return nil
}

// fieldUse is what the Go of a block reads of struct values: each field
// selected, and each struct handed whole to a call in a handler or effect;
// named are the fields of named structs that components of other packages
// the block calls read, as PKGPATH.Type.Field (namedReads).
type fieldUse struct {
	read  map[*types.Var]bool
	whole map[*types.Struct]bool
	named map[string]bool
}

// handing are the markers whose function literals are handlers or effects.
var handing = map[kind]bool{onKind: true, wrapKind: true, triggerKind: true, effectKind: true}

// handlerLiterals returns the function literals of call when it is a
// rewritten marker whose literals are handlers or effects (handing): its
// own literal arguments, and those of the handler call on.Window or
// on.Document wraps, the package's only wrappers.
func (r *rewriter) handlerLiterals(call *ast.CallExpr) []*ast.FuncLit {
	m := r.nested[call]
	if m == nil || !handing[m.m.kind] {
		return nil
	}
	var out []*ast.FuncLit
	for _, arg := range call.Args {
		switch a := ast.Unparen(arg).(type) {
		case *ast.FuncLit:
			out = append(out, a)
		case *ast.CallExpr:
			if m.m.kind == wrapKind {
				for _, inner := range a.Args {
					if fl, ok := ast.Unparen(inner).(*ast.FuncLit); ok {
						out = append(out, fl)
					}
				}
			}
		}
	}
	return out
}

// fieldUses collects the field reads of spans and of the bodies of the
// functions of the package they call, each once, and the structs of the
// values of captured, or of the expressions root reports (nil for none),
// handed whole to a call inside a handler or effect function of spans.
// passed counts, too, what the other calls of spans read of the structs
// passed to them (passedFields).
func (r *rewriter) fieldUses(spans []ast.Node, captured map[captureKey]bool, root func(ast.Expr) bool, passed bool) *fieldUse {
	info := r.pkg.Info
	u := &fieldUse{read: map[*types.Var]bool{}, whole: map[*types.Struct]bool{}, named: map[string]bool{}}
	h := &roots{info: info, captured: captured, root: root, bound: map[types.Object]ast.Expr{}, moved: map[types.Object]bool{}}
	var handlers []*ast.FuncLit
	visited := map[*ast.FuncDecl]bool{}
	for len(spans) > 0 {
		span := spans[0]
		spans = spans[1:]
		ast.Inspect(span, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return !r.unrendered[n] // children templ never renders
			case *ast.SelectorExpr:
				if s := info.Selections[n]; s != nil && s.Kind() == types.FieldVal {
					u.read[s.Obj().(*types.Var)] = true
				}
			case *ast.CallExpr:
				for _, f := range r.boundFields(n) { // bindreads.go
					u.read[f] = true
				}
				fd := r.funcDecl(n)
				switch {
				case fd != nil && !visited[fd]:
					visited[fd] = true
					spans = append(spans, fd)
				case fd == nil && passed:
					r.passedFields(n, u)
				}
				handlers = append(handlers, r.handlerLiterals(n)...)
			default:
				h.bind(n)
			}
			return true
		})
	}
	for _, fl := range handlers {
		ast.Inspect(fl.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if tv := info.Types[call.Fun]; tv.IsType() || tv.IsBuiltin() {
				return true // a conversion or a builtin hands nothing
			}
			for _, arg := range call.Args {
				if h.rooted(arg) {
					for _, s := range orderedStructs(info.TypeOf(arg)) {
						u.whole[s.st] = true
					}
				}
			}
			return true
		})
	}
	return u
}

// roots tells whether an expression is a value the block captures, or one
// root reports: bound are the expressions the range variables and local
// variables of the spans are declared from, moved those assigned or
// addressed after.
type roots struct {
	info     *types.Info
	captured map[captureKey]bool
	root     func(ast.Expr) bool
	bound    map[types.Object]ast.Expr
	moved    map[types.Object]bool
}

// bind records what the variables n declares are bound from, and the
// variables it assigns or takes the address of.
func (h *roots) bind(n ast.Node) {
	switch n := n.(type) {
	case *ast.RangeStmt:
		for _, e := range []ast.Expr{n.Key, n.Value} {
			if id, ok := e.(*ast.Ident); ok {
				if obj := h.info.Defs[id]; obj != nil {
					h.bound[obj] = n.X
				} else if obj := h.info.Uses[id]; obj != nil {
					h.moved[obj] = true
				}
			}
		}
	case *ast.AssignStmt:
		for i, l := range n.Lhs {
			id, ok := ast.Unparen(l).(*ast.Ident)
			if !ok {
				continue
			}
			if obj := h.info.Defs[id]; obj != nil && len(n.Lhs) == len(n.Rhs) {
				h.bound[obj] = n.Rhs[i]
			} else if obj := h.info.Uses[id]; obj != nil {
				h.moved[obj] = true
			}
		}
	case *ast.ValueSpec:
		for i, id := range n.Names {
			if obj := h.info.Defs[id]; obj != nil && len(n.Names) == len(n.Values) {
				h.bound[obj] = n.Values[i]
			}
		}
	case *ast.UnaryExpr:
		if id, ok := ast.Unparen(n.X).(*ast.Ident); ok && n.Op == token.AND {
			if obj := h.info.Uses[id]; obj != nil {
				h.moved[obj] = true
			}
		}
	}
}

// rooted tells whether e is a capture of the block that is not state, or
// an expression root reports, through parentheses, indexes, slices and
// fields, or a variable bound from one and never assigned after.
func (h *roots) rooted(e ast.Expr) bool {
	seen := map[types.Object]bool{}
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.IndexExpr:
			e = x.X
		case *ast.SliceExpr:
			e = x.X
		case *ast.SelectorExpr:
			s := h.info.Selections[x]
			if s == nil { // a variable of another package
				obj := h.info.Uses[x.Sel]
				return obj != nil && h.captured[captureKey{obj, ""}]
			}
			if s.Kind() != types.FieldVal {
				return false
			}
			if key, ok := h.fieldKey(x); ok && h.captured[key] {
				return true
			}
			e = x.X
		case *ast.Ident:
			obj := h.info.Uses[x]
			if obj == nil {
				return false
			}
			if h.captured[captureKey{obj, ""}] {
				return true
			}
			b, ok := h.bound[obj]
			if !ok || h.moved[obj] || seen[obj] {
				return false
			}
			seen[obj] = true
			e = b
		default:
			return h.root != nil && h.root(x)
		}
	}
}

// fieldKey returns the capture key of x, a chain of field selectors on a
// variable, as the block keys a capture of a field (capture).
func (h *roots) fieldKey(x *ast.SelectorExpr) (captureKey, bool) {
	path := ""
	var e ast.Expr = x
	for {
		switch y := e.(type) {
		case *ast.SelectorExpr:
			if s := h.info.Selections[y]; s == nil || s.Kind() != types.FieldVal {
				return captureKey{}, false
			}
			path = "." + y.Sel.Name + path
			e = y.X
		case *ast.Ident:
			obj := h.info.Uses[y]
			return captureKey{obj, path}, obj != nil
		default:
			return captureKey{}, false
		}
	}
}

// funcDecl returns the declaration of the function of the package that
// call calls, or nil: a function of another package, a builtin, a value.
func (r *rewriter) funcDecl(call *ast.CallExpr) *ast.FuncDecl {
	return r.declOf(funcOf(r.pkg.Info, call))
}

// declOf returns the declaration of fn, a function of the package, or nil.
func (r *rewriter) declOf(fn *types.Func) *ast.FuncDecl {
	if fn == nil || fn.Pkg() != r.pkg.Types {
		return nil
	}
	if r.decls == nil {
		r.decls = map[*types.Func]*ast.FuncDecl{}
		for _, f := range r.pkg.Files {
			for _, d := range f.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
					if obj, ok := r.pkg.Info.Defs[fd.Name].(*types.Func); ok {
						r.decls[obj] = fd
					}
				}
			}
		}
	}
	return r.decls[fn.Origin()]
}

// unread returns the exported fields of the structs t holds that u never
// reads, as Type.Field, in the order of the types and their fields.
func (u *fieldUse) unread(t types.Type) []string {
	var out []string
	for _, s := range orderedStructs(t) {
		if u.whole[s.st] {
			continue
		}
		for i := range s.st.NumFields() {
			if f := s.st.Field(i); f.Exported() && !u.read[f] && (s.path == "" || !u.named[s.path+"."+f.Name()]) {
				out = append(out, s.name+"."+f.Name())
			}
		}
	}
	return out
}

// namedStruct is a struct t holds, with the name it is shown by, and for a
// named type its name qualified by its package's import path.
type namedStruct struct {
	st         *types.Struct
	name, path string
}

// orderedStructs returns the structs t holds at any depth, through slices,
// arrays, maps, pointers and fields, each once, in the order met.
func orderedStructs(t types.Type) []namedStruct {
	var out []namedStruct
	seen := map[*types.Struct]bool{}
	var visit func(t types.Type, name string)
	visit = func(t types.Type, name string) {
		if t == nil {
			return
		}
		qualified := ""
		if n, ok := types.Unalias(t).(*types.Named); ok {
			name = n.Obj().Name()
			if n.Obj().Pkg() != nil {
				qualified = n.Obj().Pkg().Path() + "." + name
			}
		}
		switch u := t.Underlying().(type) {
		case *types.Struct:
			if seen[u] {
				return
			}
			seen[u] = true
			out = append(out, namedStruct{u, name, qualified})
			for i := range u.NumFields() {
				visit(u.Field(i).Type(), "struct")
			}
		case *types.Slice:
			visit(u.Elem(), "struct")
		case *types.Array:
			visit(u.Elem(), "struct")
		case *types.Pointer:
			visit(u.Elem(), "struct")
		case *types.Map:
			visit(u.Key(), "struct")
			visit(u.Elem(), "struct")
		}
	}
	visit(t, "struct")
	return out
}
