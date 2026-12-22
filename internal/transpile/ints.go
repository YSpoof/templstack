package transpile

import (
	"go/types"
	"strconv"
)

// Integers: every Go integer type but uintptr is a BigInt in the browser,
// always inside its type's range. The helpers of browser/expr.js compute
// in 64 bits (they wrap to int64), and a result of another width or of an
// unsigned type is wrapped again to it: two's complement for a signed type,
// modulo 2^bits for an unsigned one, as Go's arithmetic and conversions
// wrap. Since every result is reduced modulo 2^64 first, and 2^bits divides
// 2^64, wrapping the 64-bit result gives the same value as wrapping the
// exact one.
//
// Only int travels to the browser (the wire format has one integer type,
// internal/render), so another integer type is a value of translated code
// only: a local, a parameter or result of a called function, a field of a
// struct the code builds. A capture of one is refused unless the caller
// binds captures to values of its own (BrowserLocals).

// intType returns the width and signedness of an integer type the
// translator carries; int and uint have 64 bits, as on every server the
// framework supports. ok is false for any other type, uintptr included.
func intType(t types.Type) (bits int, signed, ok bool) {
	b, isBasic := types.Default(types.Unalias(t)).Underlying().(*types.Basic)
	if !isBasic {
		return 0, false, false
	}
	switch b.Kind() {
	case types.Int, types.Int64:
		return 64, true, true
	case types.Int32:
		return 32, true, true
	case types.Int16:
		return 16, true, true
	case types.Int8:
		return 8, true, true
	case types.Uint, types.Uint64:
		return 64, false, true
	case types.Uint32:
		return 32, false, true
	case types.Uint16:
		return 16, false, true
	case types.Uint8:
		return 8, false, true
	}
	return 0, false, false
}

// sized reports an integer type other than int (or a named type over
// int): one that does not travel.
func sized(t types.Type) bool {
	b, ok := types.Default(types.Unalias(t)).Underlying().(*types.Basic)
	_, _, isInt := intType(t)
	return ok && isInt && b.Kind() != types.Int
}

// isRuneOrByte reports an int32 or uint8, the integer types go vet lets a
// conversion to string take.
func isRuneOrByte(t types.Type) bool {
	b, ok := types.Default(types.Unalias(t)).Underlying().(*types.Basic)
	return ok && (b.Kind() == types.Int32 || b.Kind() == types.Uint8)
}

// holdsSized reports a value type with a sized integer anywhere inside it:
// the type itself, an optional value's, a slice's elements or a struct's
// fields.
func holdsSized(t types.Type) bool { return holdsSizedAt(t, 0) }

func holdsSizedAt(t types.Type, depth int) bool {
	if depth > maxDepth {
		return false
	}
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Slice:
		return holdsSizedAt(u.Elem(), depth+1)
	case *types.Pointer:
		// An optional value: a pointer to a scalar.
		return kindOf(t) == optionalKind && sized(u.Elem())
	case *types.Struct:
		for f := range u.Fields() {
			if !leftOut(f.Type()) && holdsSizedAt(f.Type(), depth+1) {
				return true
			}
		}
		return false
	}
	return sized(t)
}

// travels reports a value type the wire format carries: a value with no
// sized integer inside.
func travels(t types.Type) bool { return kindOf(t).value() && !holdsSized(t) }

// wrapInt writes js, an integer of type t computed by the 64-bit helpers,
// reduced to t's range. An int or int64 is already.
func wrapInt(t types.Type, js string) string {
	if bits, signed, ok := intType(t); ok && !(bits == 64 && signed) {
		return reduce(bits, signed, js)
	}
	return js
}

// reduce writes js reduced to the range of a signed or unsigned integer of
// bits bits.
func reduce(bits int, signed bool, js string) string {
	if signed {
		return "$.intN(" + strconv.Itoa(bits) + ", " + js + ")"
	}
	return "$.uintN(" + strconv.Itoa(bits) + ", " + js + ")"
}

// intConversion converts js, an integer of type from, to the integer type
// to: unchanged when to's range holds from's, else wrapped as Go wraps,
// int32(int64(1)<<40) to 0, uint8(-1) to 255 and int(uint64(1)<<63) to
// the smallest int.
func intConversion(to, from types.Type, js string) string {
	tb, ts, _ := intType(to)
	fb, fs, _ := intType(from)
	if ts == fs && tb >= fb || ts && !fs && tb > fb {
		return js
	}
	return reduce(tb, ts, js)
}
