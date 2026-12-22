package render

import (
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"
)

// QueryValueBytes is the longest value, in bytes of decoded UTF-8, that URL
// state reads from a query or writes to one (add-url-state);
// browser/testdata/limits.json holds it for both sides.
const QueryValueBytes = 1024

// stateKey is the rule of the keys of URL state and snapshots: an ASCII
// letter, then ASCII letters, digits, "-", "_" and ".", at most 32 bytes.
// The leading letter keeps "_"-prefixed keys for the framework (_form).
// browser/testdata/names.json (stateKeys) pins it for both sides.
var stateKey = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]{0,31}$`)

// ValidStateKey reports whether key may name URL state or a snapshot.
func ValidStateKey(key string) bool { return stateKey.MatchString(key) }

// queryValue returns the decoded value of the one pair of the raw query
// (without "?") whose decoded key is key, and false when there is none or
// more than one, or the value exceeds QueryValueBytes. The rule is the
// browser's too (browser/urlState.js, browser/testdata/query.json): pairs
// split at "&" and at the first "=", "+" is a space, escapes are UTF-8; a
// pair with a malformed escape, invalid UTF-8 or a ";" is skipped, as
// url.ParseQuery skips it.
func queryValue(raw, key string) (string, bool) {
	found, count := "", 0
	for part := range strings.SplitSeq(raw, "&") {
		if part == "" || strings.Contains(part, ";") {
			continue
		}
		k, v, _ := strings.Cut(part, "=")
		k, errKey := url.QueryUnescape(k)
		v, errValue := url.QueryUnescape(v)
		if errKey != nil || errValue != nil || !utf8.ValidString(k) || !utf8.ValidString(v) || k != key {
			continue
		}
		found, count = v, count+1
	}
	return found, count == 1 && len(found) <= QueryValueBytes
}

// QueryHas reports whether the raw query holds key, whatever its value: the
// reading of a presence flag (rx.QueryFlag). A key whose value Query would
// not read (several pairs, a value over QueryValueBytes) reads false.
func QueryHas(raw, key string) bool {
	_, ok := queryValue(raw, key)
	return ok
}

// ReadQuery returns the value of key in the raw query as a T in its text
// form (an int and a float64 in canonical form, a bool as true or false),
// or initial when the query holds none, several, or one that is not of
// that form.
func ReadQuery[T Scalar](raw, key string, initial T) T {
	text, ok := queryValue(raw, key)
	if !ok {
		return initial
	}
	v := reflect.New(reflect.TypeFor[T]()).Elem()
	switch v.Kind() {
	case reflect.String:
		v.SetString(text)
	case reflect.Bool:
		switch text {
		case "true":
			v.SetBool(true)
		case "false":
		default:
			return initial
		}
	case reflect.Float64:
		f, err := parseFloat(text)
		if err != nil {
			return initial
		}
		v.SetFloat(f)
	default:
		// The width of the type, as the value codec reads ints: on a 32-bit
		// platform a larger number is refused instead of wrapping.
		n, err := parseInt(text, v.Type().Bits())
		if err != nil {
			return initial
		}
		v.SetInt(n)
	}
	return v.Interface().(T)
}

// queryText returns the text of a value in a query, form-encoded: ASCII
// letters, digits and *-._ as they are, a space as "+", every other byte
// percent-encoded; false for text longer than QueryValueBytes, which is not
// written. Only the browser writes URL state; the server's copy pins the
// shared table.
func queryText(text string) (string, bool) {
	if len(text) > QueryValueBytes {
		return "", false
	}
	var b strings.Builder
	for i := range len(text) {
		switch c := text[i]; {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', strings.IndexByte("*-._", c) >= 0:
			b.WriteByte(c)
		case c == ' ':
			b.WriteByte('+')
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String(), true
}

// DeclareState records that the render declares state of kind ("q" URL
// state, "s" a snapshot) under key, and reports false when it did already:
// a key is declared once per page and kind.
func (rc *Context) DeclareState(kind, key string) bool {
	ok, _ := rc.DeclareStateBy(kind, key, nil)
	return ok
}

// DeclareStateBy is DeclareState through the handle by (rx.QueryHandle,
// rx.SnapshotHandle; nil for a direct call): every declaration of a key
// through one handle is the key's one declaration, so only one of another
// handle, or a direct call, reports false, with what declared the key
// first (its handle, nil for a direct call).
func (rc *Context) DeclareStateBy(kind, key string, by any) (ok bool, first any) {
	if first, ok := rc.stateKeys[kind+" "+key]; ok {
		return by != nil && first == by, first
	}
	if rc.stateKeys == nil {
		rc.stateKeys = map[string]any{}
	}
	rc.stateKeys[kind+" "+key] = by
	return true, nil
}

// DeclaresState reports whether the render declared state of kind.
func (rc *Context) DeclaresState(kind string) bool {
	for k := range rc.stateKeys {
		if strings.HasPrefix(k, kind+" ") {
			return true
		}
	}
	return false
}
