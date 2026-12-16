package transpile

import (
	"go/types"
	"slices"
	"strings"
)

// Signals, derived values, If, Event, Format and the slice helpers come from
// package rx, procedures from package ui.
// They are recognized by the package of the object a name resolves to, so a
// dot import or an import under another name changes nothing.
const (
	rxPath = "github.com/yspoof/templstack/rx"
	uiPath = "github.com/yspoof/templstack/ui"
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
)

func (k kind) scalar() bool { return k >= boolKind && k <= stringKind }

// value reports a kind that is a plain value: a scalar, a struct or a
// slice. Only values can be struct fields, slice elements and signal
// contents, and only values and signals can be captured.
func (k kind) value() bool { return k.scalar() || k == structKind || k == sliceKind }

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
		if args := named.TypeArgs(); args.Len() == 1 && kindAt(args.At(0), depth+1).value() {
			return signalKind
		}
		return unsupported
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch u.Kind() {
		case types.Bool:
			return boolKind
		case types.Int:
			return intKind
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
		if !f.Exported() || f.Embedded() || u.Tag(i) != "" || !kindAt(f.Type(), depth+1).value() {
			return i
		}
	}
	return -1
}

// comparable reports a value type that == accepts: no slice anywhere
// inside.
func comparable(t types.Type) bool {
	switch kindOf(t) {
	case sliceKind:
		return false
	case structKind:
		for _, f := range fields(t) {
			if !comparable(f.Type()) {
				return false
			}
		}
	}
	return true
}

// fields lists the fields of a struct type, which kindOf has accepted.
func fields(t types.Type) []*types.Var {
	return slices.Collect(t.Underlying().(*types.Struct).Fields())
}

func elem(t types.Type) types.Type { return t.Underlying().(*types.Slice).Elem() }

// isComputed reports an rx.Computed, a derived value. It is a signal that
// expressions may only read.
func isComputed(t types.Type) bool { return isNamed(t, rxPath, "Computed") }

// unexported names the first unexported field inside t, or returns "".
func unexported(t types.Type) string { return unexportedAt(t, 0) }

func unexportedAt(t types.Type, depth int) string {
	if depth > maxDepth {
		return ""
	}
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Slice:
		return unexportedAt(u.Elem(), depth+1)
	case *types.Struct:
		for f := range u.Fields() {
			if !f.Exported() {
				return "the unexported field " + f.Name() + " of " + typeName(t)
			}
			if s := unexportedAt(f.Type(), depth+1); s != "" {
				return s
			}
		}
	}
	return ""
}

func isEvent(t types.Type) bool { return isNamed(t, rxPath, "Event") }

// isNamed reports a type declared in the package at path under one of
// names, or an instance of it.
func isNamed(t types.Type, path string, names ...string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && slices.ContainsFunc(names, func(name string) bool { return inPackage(named.Obj(), path, name) })
}

func isFunc(t types.Type) bool {
	_, ok := t.Underlying().(*types.Signature)
	return ok
}

func inPackage(obj types.Object, path, name string) bool {
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}

// typeName writes types as the user wrote them: `rx.Signal[int]`, not the
// full import path.
func typeName(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Name() })
}

// convertClause names what to write instead of a sized or unsigned integer
// type or float32, which have no JavaScript form: one integer type keeps
// the Go and JavaScript sides identical. It is empty for any other type.
func convertClause(t types.Type) string {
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

func captureCode(t types.Type) byte {
	if isProc(t) {
		return 'p'
	}
	if isRef(t) {
		return 'r'
	}
	if isShard(t) {
		return 'h'
	}
	if isForm(t) {
		return 'F'
	}
	if IsResource(t) {
		return 'q'
	}
	return captureCodes[kindOf(t)]
}

// captureCodes gives the wire code of each kind a capture can have. A
// struct or slice is c, for composite; JS.Types describes it in full.
var captureCodes = map[kind]byte{
	signalKind: 's',
	intKind:    'i',
	floatKind:  'f',
	stringKind: 't',
	boolKind:   'b',
	structKind: 'c',
	sliceKind:  'c',
}

// descriptor writes the full type of a capture in the grammar documented on
// JS.Types.
func descriptor(t types.Type) string {
	switch k := kindOf(t); {
	case isProc(t):
		return "p"
	case isRef(t):
		return "r"
	case isShard(t):
		return "h"
	case isForm(t):
		return "F"
	case IsResource(t):
		return "q"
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
	default:
		return string(captureCodes[k])
	}
}

// Descriptor returns the type descriptor of t, as JS.Types writes those of
// captures.
func Descriptor(t types.Type) string { return descriptor(t) }
