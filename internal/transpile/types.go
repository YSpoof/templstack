package transpile

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// Signals, derived values, If, Event, Format and the slice helpers come from
// package rx, procedures from package ui.
// They are recognized by the package of the object a name resolves to, so a
// dot import or an import under another name changes nothing.
const (
	rxPath     = "github.com/yspoof/templstack/rx"
	renderPath = "github.com/yspoof/templstack/internal/render"
	uiPath     = "github.com/yspoof/templstack/ui"
	formatPath = "github.com/yspoof/templstack/format"
	templPath  = "github.com/a-h/templ"
)

// kind is the JavaScript representation of a Go type.
type kind int

const (
	unsupported kind = iota
	boolKind
	intKind
	floatKind
	stringKind
	signalKind
	funcKind
	structKind
	sliceKind
	// optionalKind is a pointer to a scalar, *bool, *int (or another
	// integer type), *float64 or *string, an optional value: null or the
	// scalar. Translated code compares it with nil, dereferences it and
	// passes it on; Go's pointer identity is never seen (holdsOptional).
	optionalKind
)

func (k kind) scalar() bool { return k >= boolKind && k <= stringKind }

// value reports a kind that is a plain value: a scalar, an optional
// scalar, a struct or a slice. Only values can be struct fields, slice
// elements and signal contents, and only values and signals can be
// captured.
func (k kind) value() bool {
	return k.scalar() || k == optionalKind || k == structKind || k == sliceKind
}

// maxDepth ends the walk through nested function types, so a recursive type
// such as `type F func(F)` is unsupported instead of an endless loop.
const maxDepth = 8

func kindOf(t types.Type) kind { return kindAt(t, 0) }

func kindAt(t types.Type, depth int) kind {
	if t == nil || depth > maxDepth {
		return unsupported
	}
	t = types.Default(types.Unalias(t))
	if named, ok := t.(*types.Named); ok && isNamed(named, rxPath, "Signal", "Computed") {
		// A signal's value travels: no sized integer inside (ints.go).
		if args := named.TypeArgs(); args.Len() == 1 && kindAt(args.At(0), depth+1).value() && !holdsSized(args.At(0)) {
			return signalKind
		}
		return unsupported
	}
	if _, _, ok := intType(t); ok {
		return intKind
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		// A named pointer type has methods and an identity of Go's own.
		if _, named := t.(*types.Named); !named && kindAt(u.Elem(), depth+1).scalar() {
			return optionalKind
		}
	case *types.Basic:
		switch u.Kind() {
		case types.Bool:
			return boolKind
		case types.Float64:
			return floatKind
		case types.String:
			return stringKind
		}
	case *types.Signature:
		if u.Variadic() || u.Recv() != nil || u.TypeParams().Len() > 0 || u.Results().Len() > 1 {
			return unsupported
		}
		for _, tuple := range []*types.Tuple{u.Params(), u.Results()} {
			for v := range tuple.Variables() {
				if kindAt(v.Type(), depth+1) == unsupported {
					return unsupported
				}
			}
		}
		return funcKind
	case *types.Slice:
		if kindAt(u.Elem(), depth+1).value() {
			return sliceKind
		}
	case *types.Struct:
		// As the value codec (render.Descriptor): no struct at the deepest
		// level, not even an empty one.
		if depth == maxDepth {
			return unsupported
		}
		if blockingField(u, depth) >= 0 {
			return unsupported
		}
		return structKind
	}
	return unsupported
}

// blockingField returns the index of the first field of struct u, at
// depth, that keeps it from being a value type, or -1. Exported fields
// only: an unexported field could hold state the browser must not see.
// Embedded fields and tags would need rules of their own.
func blockingField(u *types.Struct, depth int) int {
	for i := range u.NumFields() {
		f := u.Field(i)
		if leftOut(f.Type()) {
			continue
		}
		if !f.Exported() || f.Embedded() || u.Tag(i) != "" || !kindAt(f.Type(), depth+1).value() {
			return i
		}
	}
	return -1
}

// comparable reports a value type that == accepts: no slice anywhere
// inside, no optional value, whose pointer Go compares, and no field left
// out (leftOut), which Go compares and the browser does not hold.
func comparable(t types.Type) bool {
	switch kindOf(t) {
	case sliceKind, optionalKind:
		return false
	case structKind:
		if slices.ContainsFunc(slices.Collect(t.Underlying().(*types.Struct).Fields()), func(f *types.Var) bool { return leftOut(f.Type()) }) {
			return false
		}
		for _, f := range fields(t) {
			if !comparable(f.Type()) {
				return false
			}
		}
	}
	return true
}

// fields lists the fields of a struct type, which kindOf has accepted,
// that travel: every one but those left out (leftOut).
func fields(t types.Type) []*types.Var {
	var out []*types.Var
	for f := range t.Underlying().(*types.Struct).Fields() {
		if !leftOut(f.Type()) {
			out = append(out, f)
		}
	}
	return out
}

// leftOutKind names the type of a struct field that never travels, as
// render's leftOut finds it: "file field" for a *multipart.FileHeader,
// "stored file field" for a ui.StoredFile, one or a slice of them; "" for
// any other. A struct travels without such fields.
func leftOutKind(t types.Type) string {
	if s, ok := types.Unalias(t).(*types.Slice); ok {
		t = s.Elem()
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok && isNamed(p.Elem(), "mime/multipart", "FileHeader") {
		return "file field"
	}
	if isNamed(t, renderPath, "StoredFile") {
		return "stored file field"
	}
	return ""
}

// leftOut reports the type of a struct field that never travels
// (leftOutKind).
func leftOut(t types.Type) bool { return leftOutKind(t) != "" }

// leftOutRead fails the read of the field sel selects, field, when it never
// travels (leftOutKind), and reports whether it did.
func (t *translator) leftOutRead(sel *ast.SelectorExpr, field types.Object) bool {
	kind := leftOutKind(field.Type())
	if kind == "" {
		return false
	}
	t.fail(sel.Pos(), "reads "+sel.Sel.Name+" of "+types.ExprString(sel.X)+", a "+kind+", which does not reach the browser: show it from a resource")
	return true
}

func elem(t types.Type) types.Type { return t.Underlying().(*types.Slice).Elem() }

// pointee is the scalar type an optional value of type t points to.
func pointee(t types.Type) types.Type { return t.Underlying().(*types.Pointer).Elem() }

// holdsOptional reports an optional value, or a struct with one inside:
// Go's == compares the pointers there, which the browser does not hold.
func holdsOptional(t types.Type) bool {
	switch kindOf(t) {
	case optionalKind:
		return true
	case structKind:
		return slices.ContainsFunc(fields(t), func(f *types.Var) bool { return holdsOptional(f.Type()) })
	}
	return false
}

// isSignal reports an rx.Signal or rx.Computed of a value.
func isSignal(t types.Type) bool { return kindOf(t) == signalKind }

// isComputed reports an rx.Computed, a derived value. It is a signal that
// expressions may only read.
func isComputed(t types.Type) bool { return isNamed(t, rxPath, "Computed") }

// whyNot names the first field that keeps t, a struct or a slice of
// structs, from being a value type that travels, or returns "": the
// unexported field secret of app.Hidden, the field Post.CreatedAt of type
// time.Time, the field File.Size of type int64. A field whose type is a
// struct or slice of the same package, or unnamed, is followed inside, so
// the field named is the one to change; a type of another package, as
// time.Time, is named as it is. hint says what to write instead, or is
// empty.
func whyNot(t types.Type) (reason, hint string) { return whyNotAt(t, 0) }

func whyNotAt(t types.Type, depth int) (string, string) {
	if depth > maxDepth {
		return "", ""
	}
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Slice:
		return whyNotAt(u.Elem(), depth+1)
	case *types.Struct:
		i := blockingField(u, depth)
		if i < 0 {
			i = slices.IndexFunc(slices.Collect(u.Fields()), func(f *types.Var) bool { return !leftOut(f.Type()) && holdsSized(f.Type()) })
		}
		if i < 0 {
			return "", ""
		}
		f := u.Field(i)
		if flaw := fieldFlaw(u, i); flaw != "" {
			return flaw + " of " + typeName(t), ""
		}
		if follows(t, f.Type()) {
			if s, hint := whyNotAt(f.Type(), depth+1); s != "" {
				return s, hint
			}
		}
		hint := viewHint
		if sized(f.Type()) {
			hint = convertClause(f.Type())
		}
		return "the field " + shortName(t) + f.Name() + " of type " + typeName(f.Type()), hint
	}
	return "", ""
}

// fieldFlaw names field i of u when its declaration, whatever its type,
// keeps u from being a value type (blockingField): "the unexported field
// secret", an embedded or a tagged one; "" otherwise.
func fieldFlaw(u *types.Struct, i int) string {
	switch f := u.Field(i); {
	case !f.Exported():
		return "the unexported field " + f.Name()
	case f.Embedded():
		return "the embedded field " + f.Name()
	case u.Tag(i) != "":
		return "the tagged field " + f.Name()
	}
	return ""
}

// follows reports whether whyNot looks inside field, a field's type in the
// struct type t: a struct or slice, unnamed or of t's package.
func follows(t, field types.Type) bool {
	switch field.Underlying().(type) {
	case *types.Struct, *types.Slice:
	default:
		return false
	}
	named, ok := types.Unalias(field).(*types.Named)
	if !ok {
		return true
	}
	owner, ok := types.Unalias(t).(*types.Named)
	return ok && owner.Obj().Pkg() == named.Obj().Pkg()
}

// shortName is the name of a named struct type and a dot, as "Post.", or
// "" for an unnamed one.
func shortName(t types.Type) string {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return named.Obj().Name() + "."
	}
	return ""
}

// viewHint says what to write instead of a struct with a field that is no
// value.
const viewHint = "; the browser holds bools, integers, floats, strings, optional ones (*bool, *int, *float64, *string) and structs and slices of these: " +
	"give the template a view type of the fields it reads, a time as an int of milliseconds or a ready string, an id as a string"

func isEvent(t types.Type) bool { return isNamed(t, rxPath, "Event") }

// isNamed reports a type declared in the package at path under one of
// names, or an instance of it.
func isNamed(t types.Type, path string, names ...string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && inPackage(named.Obj(), path, names...)
}

func isFunc(t types.Type) bool {
	_, ok := t.Underlying().(*types.Signature)
	return ok
}

// inPackage reports an object declared in the package at path under one
// of names.
func inPackage(obj types.Object, path string, names ...string) bool {
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == path && slices.Contains(names, obj.Name())
}

// typeName writes types as the user wrote them: `rx.Signal[int]`, not the
// full import path.
func typeName(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Name() })
}

// convertClause names what to write instead of a sized or unsigned integer
// type or float32, which have no JavaScript form: one integer type keeps
// the Go and JavaScript sides identical; a pointer to one; a named pointer
// type, which does not travel. It is empty for any other type.
func convertClause(t types.Type) string {
	if p, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
		if _, named := types.Unalias(t).(*types.Named); named {
			return "; a named pointer type does not travel; use " + typeName(types.NewPointer(p.Elem()))
		}
		return convertClause(p.Elem())
	}
	b, ok := types.Unalias(t).Underlying().(*types.Basic)
	if !ok {
		return ""
	}
	switch b.Kind() {
	case types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Uintptr:
		return "; use int and convert at the boundary, as int(id)"
	case types.Float32:
		return "; use float64"
	}
	return ""
}

// handleCode is the code of a handle, which is its whole descriptor too: a
// procedure, an element reference, a shard, a form or a resource; 0 for
// any other type.
func handleCode(t types.Type) byte {
	switch {
	case isProc(t):
		return 'p'
	case isRef(t):
		return 'r'
	case isShard(t):
		return 'h'
	case isForm(t):
		return 'F'
	case IsResource(t):
		return 'q'
	}
	return 0
}

// captureCode is the code of a capture of type t (JS.Codes); 0 for a type
// the wire format does not carry.
func captureCode(t types.Type) byte {
	if code := handleCode(t); code != 0 {
		return code
	}
	k := kindOf(t)
	if k.value() && holdsSized(t) {
		return 0
	}
	return captureCodes[k]
}

// captureCodes gives the wire code of each kind a capture can have. A
// struct or slice is c, for composite; JS.Types describes it in full.
var captureCodes = map[kind]byte{
	signalKind:   's',
	intKind:      'i',
	floatKind:    'f',
	stringKind:   't',
	boolKind:     'b',
	structKind:   'c',
	sliceKind:    'c',
	optionalKind: 'o',
}

// descriptor writes the full type of a capture in the grammar documented on
// JS.Types. A value that does not travel (holdsSized) has none, as any
// other type outside the vocabulary: the byte 0.
func descriptor(t types.Type) string {
	if code := handleCode(t); code != 0 {
		return string(code)
	}
	switch k := kindOf(t); {
	case k.value() && holdsSized(t):
		return "\x00"
	case k == signalKind:
		return "s" + descriptor(types.Unalias(t).(*types.Named).TypeArgs().At(0))
	case k == sliceKind:
		return "[" + descriptor(elem(t)) + "]"
	case k == structKind:
		var parts []string
		for _, f := range fields(t) {
			parts = append(parts, f.Name()+":"+descriptor(f.Type()))
		}
		return "{" + strings.Join(parts, ",") + "}"
	case k == optionalKind:
		return "?" + descriptor(pointee(t))
	default:
		return string(captureCodes[k])
	}
}

// Descriptor returns the type descriptor of t, as JS.Types writes those of
// captures.
func Descriptor(t types.Type) string { return descriptor(t) }
