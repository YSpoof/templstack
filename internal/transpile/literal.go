package transpile

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// constant emits the value go/types computed for e. Both sides then see
// only Go's result, whatever operators produced it. A value that depends on
// the build target is refused (targetconst.go).
func (t *translator) constant(e ast.Expr, tv types.TypeAndValue) string {
	if !t.sameEverywhere(e) {
		return ""
	}
	v := tv.Value
	switch kindOf(tv.Type) {
	case boolKind:
		if v.Kind() == constant.Bool {
			return strconv.FormatBool(constant.BoolVal(v))
		}
	case intKind:
		// Go checked the constant against its type: a uint64 may pass
		// the int64 range.
		if i := constant.ToInt(v); i.Kind() == constant.Int {
			return negative(i.ExactString() + "n")
		}
	case floatKind:
		if v.Kind() == constant.Int || v.Kind() == constant.Float {
			f, _ := constant.Float64Val(v)
			// 'g' with precision -1 is the shortest text that parses back
			// to the same bits, in JavaScript as in Go.
			return negative(strconv.FormatFloat(f, 'g', -1, 64))
		}
	case stringKind:
		if v.Kind() == constant.String {
			s := constant.StringVal(v)
			if !utf8.ValidString(s) {
				t.reject(e.Pos(), "a string constant that is not valid UTF-8")
				return ""
			}
			return quote(s)
		}
	}
	t.fail(e.Pos(), "a constant of type "+typeName(types.Default(tv.Type))+notSupported+convertClause(tv.Type))
	return ""
}

// constString returns the value of e when it is a constant string.
func constString(info *types.Info, e ast.Expr) (string, bool) {
	if v := info.Types[e].Value; v != nil && v.Kind() == constant.String {
		return constant.StringVal(v), true
	}
	return "", false
}

// negative parenthesizes a negative literal, so `-` never meets another
// operator: `a - -1` stays readable as `(a - (-1))`.
func negative(lit string) string {
	if strings.HasPrefix(lit, "-") {
		return "(" + lit + ")"
	}
	return lit
}

// quote writes s as a JavaScript string literal of printable ASCII only: it
// escapes the double quote and the backslash, writes every control character
// and every character outside ASCII as \uXXXX (a surrogate pair above the
// basic plane), and leaves <, >, & and the backtick as they are. That
// suffices for where the generated script goes: it is served as an external
// module, never inside an HTML element, and embedded in Go source through
// strconv.Quote. It would not suffice inside a script element.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, unit := range utf16.Encode([]rune(s)) {
		switch {
		case unit == '"' || unit == '\\':
			b.WriteByte('\\')
			b.WriteByte(byte(unit))
		case unit >= 0x20 && unit < 0x7f:
			b.WriteByte(byte(unit))
		default:
			fmt.Fprintf(&b, `\u%04x`, unit)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// Quote writes s as a JavaScript string literal by quote's rule, for the
// generator's own code around translated expressions.
func Quote(s string) string { return quote(s) }
