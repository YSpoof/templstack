package render

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The encoder recognizes signals, procedures and shards through these
// functions, which packages rx and ui set when they are initialized. They
// define the types, and render cannot import them without a cycle; an
// interface would need an exported method on those types, which
// applications would see.
var (
	// SignalOf reports whether c is a signal, and its identity and value.
	SignalOf = func(c any) (id ID, value any, ok bool) { return ID{}, nil, false }
	// BindingOf returns the binding member of signal c's entries (URL
	// state: ["q", KEY, INITIAL], then its words flag, shared and render; a
	// snapshot: ["s", KEY], then shared for a handle's; a storage signal:
	// ["l", KEY], ["t", KEY], ["m", KEY], ["b", KEY] or ["e", NAME]), or
	// nil.
	BindingOf = func(c any) []any { return nil }
	// ProcOf reports whether c is a procedure, and its name.
	ProcOf = func(c any) (name string, ok bool) { return "", false }
	// StreamOf reports whether c is a stream, and its name. ProcOf reports
	// a stream too, which a payload writes as a procedure.
	StreamOf = func(c any) (name string, ok bool) { return "", false }
	// RefOf reports whether c is an element reference, and its identity.
	RefOf = func(c any) (id ID, ok bool) { return ID{}, false }
	// ProcPolicy returns the wire name of the call policy of procedure
	// name, "" for the default, which travels as the name alone.
	ProcPolicy = func(name string) string { return "" }
	// ProcRefreshes returns the names of the shards and of the resources
	// procedure name declares with ui.Refreshes, nil for none.
	ProcRefreshes = func(name string) (shards, resources []string) { return nil, nil }
	// StreamRestarts reports whether stream name is declared with
	// ui.Restart.
	StreamRestarts = func(name string) bool { return false }
	// ShardOf reports whether c is a shard, and its name.
	ShardOf = func(c any) (name string, ok bool) { return "", false }
	// NewEvent returns an rx.Event with the given state, for tests that run
	// a handler on the server.
	NewEvent func(value string, checked bool, key string) any
)

// EventNameRule is the rule of ValidEventName, for messages.
const EventNameRule = "an event name holds visible ASCII characters only, no space and none of \" ' ` < > / = &"

// ValidEventName reports whether name can be the event of a handler
// marker: visible ASCII characters (0x21 to 0x7E) without the characters
// that the attribute name rule of templ excludes. The marker's fields are
// separated by white space, which the browser finds in more characters
// than ASCII has (U+2028, U+3000, U+FEFF, ...), so only ASCII is safe.
func ValidEventName(name string) bool {
	return name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return r < 0x21 || r > 0x7e || strings.ContainsRune(`"'>/=<`+"`&", r)
	})
}

// CommentEscaper makes a JSON payload safe inside an HTML comment. The
// replaced characters occur only inside JSON strings, because the numbers of
// values travel as strings and every bare number a payload writes is
// non-negative (identities, generations, limits: no time limit is 0,
// WireLimit), so the \u escapes are valid JSON and the comment cannot be
// ended or nested early.
var CommentEscaper = strings.NewReplacer("-", `\u002d`, "<", `\u003c`, ">", `\u003e`, "&", `\u0026`)

// Payload writes captures as the JSON array of the wire format, one entry
// per capture: [id, TYPE, value] for a signal, a derived value as
// the writer's derived writes it, the name for a procedure ([name, policy] for one
// with a policy other than the default, [name, policy, "restart"] for a
// stream declared with ui.Restart, [name, policy, SHARDS] for one declared
// with ui.Refreshes) or a shard, the name for a resource ([NAME, WORD...]
// with the words of its options), [NAME, ERRORS] for a
// form (FormCapture), [NAME, KEY, ERRORS] for an instance with a key, and
// the encoded value (EncodeValue) for any other value, null for a nil
// optional value. A derived value reached several times is written in full
// once. A procedure, stream, shard, resource or form of no name, a handle
// left at its zero value (an options field a caller leaves out), is null:
// the browser reads its state as the server does, nothing pending and
// nothing failed, and refuses to act on it (wire.js zeroHandles).
func Payload(captures []any) (string, error) { return (*Context)(nil).Payload(captures) }

// Payload is the function Payload for a marker of the render rc. In a
// render that keeps a signal table (KeepTable) a signal or derived value is
// written as [id] and a form as its name ([NAME, KEY] for an instance
// with a key), and their entries go to the
// table (table.go). rc may be nil.
func (rc *Context) Payload(captures []any) (string, error) {
	w := writer{rc: rc, seen: map[int]bool{}}
	entries := make([]any, len(captures))
	for i, c := range captures {
		entry, err := w.entry(c)
		if err != nil {
			return "", fmt.Errorf("capture %d: %w", i, err)
		}
		entries[i] = entry
	}
	if payload, ok := appendEntry(nil, entries); ok {
		return string(payload), nil
	}
	payload, err := json.Marshal(entries, json.Deterministic(true)) // the errors of a form capture in order
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

// appendEntry appends e as json.Marshal writes it when e is made of the
// common entries only: strings, ints, booleans, encoded values and lists
// of them. ok is false for anything else, such as the errors of a form,
// and for a string that is not valid UTF-8: json.Marshal writes or refuses
// those. An encoded value (jsontext.Value) here is one appendEncoded wrote,
// valid and compact, which json.Marshal would copy as it is.
func appendEntry(dst []byte, e any) (out []byte, ok bool) {
	switch e := e.(type) {
	case nil:
		return append(dst, "null"...), true
	case string:
		out, err := jsontext.AppendQuote(dst, e)
		return out, err == nil
	case int:
		return strconv.AppendInt(dst, int64(e), 10), true
	case bool:
		return strconv.AppendBool(dst, e), true
	case jsontext.Value:
		return append(dst, e...), true
	case []any:
		dst = append(dst, '[')
		for i, x := range e {
			if i > 0 {
				dst = append(dst, ',')
			}
			if dst, ok = appendEntry(dst, x); !ok {
				return dst, false
			}
		}
		return append(dst, ']'), true
	}
	return dst, false
}

// writer writes the entries of one payload: rc is the render's, or nil,
// and seen is derived's, keyed by ID.Key.
type writer struct {
	rc   *Context
	seen map[int]bool
}

// entry writes one capture.
func (w writer) entry(c any) (any, error) {
	// A handle of no name, left at its zero value, is null.
	if name, words, ok := ResourceOf(c); ok {
		// The expression table gives the type q: the name and options are
		// enough. What the table carries is decided by the reads
		// (ConsumeResource), not by the capture.
		if name == "" {
			return nil, nil
		}
		return resourceWire(name, words), nil
	}
	if name, ok := ProcOf(c); ok {
		if name == "" {
			return nil, nil
		}
		return procEntry(name), nil
	}
	if name, ok := ShardOf(c); ok {
		// The same with the type h.
		if name == "" {
			return nil, nil
		}
		return name, nil
	}
	if f, ok := c.(FormCapture); ok {
		if f.Name == "" {
			return nil, nil
		}
		// The type F: the name and the errors the page starts from.
		if f.Errors == nil {
			f.Errors = map[string]string{}
		}
		if t := w.rc.recording(); t != nil {
			return t.recordForm(f, w.rc.InFrame())
		}
		return f.entry(), nil
	}
	if id, ok := RefOf(c); ok {
		// The expression table gives the type r: the identity is the entry.
		return id.Wire(), nil
	}
	if entry, ok, err := w.derived(c); ok {
		return entry, err
	}
	if id, value, ok := SignalOf(c); ok {
		full := func() (any, error) { return w.bound(c, id, value) }
		if t := w.rc.recording(); t != nil {
			return t.recordSignal(id, full, w.rc.opaque == 0)
		}
		return full()
	}
	if c == nil {
		return nil, fmt.Errorf("nil is not a value of the reactive vocabulary")
	}
	return EncodeValue(reflect.ValueOf(c))
}

// procEntry returns the entry of the procedure name. The expression table
// gives the type p, so the name is enough; a policy other than the default
// travels beside it. What comes after the policy has it written, overlap
// for the default: a restarting stream's mark, or the shards a procedure
// declares with ui.Refreshes and fourth its resources ([] shards then for
// none). A declared time limit comes last, its whole milliseconds, 0 for
// none (WireLimit): the policy is written then too.
func procEntry(name string) any {
	policy := ProcPolicy(name)
	written := cmp.Or(policy, "overlap")
	shards, resources := ProcRefreshes(name)
	var entry []any
	switch {
	case StreamRestarts(name):
		return []any{name, written, "restart"}
	case resources != nil:
		entry = []any{name, written, append([]string{}, shards...), resources}
	case shards != nil:
		entry = []any{name, written, shards}
	default:
		entry = []any{name, written}
	}
	if limit := ProcTimeLimit(name); limit != 0 {
		return append(entry, WireLimit(limit))
	}
	if len(entry) == 2 && policy == "" {
		return name
	}
	return entry
}

// ProcTimeLimit returns the time limit procedure name is declared with
// (ui.TimeLimit) in whole milliseconds, -1 for none, 0 for the browser's
// default, which travels as nothing.
var ProcTimeLimit = func(name string) int64 { return 0 }

// WireLimit returns the time limit ms, declared, as ProcTimeLimit and
// FormTimeLimit return it, as every payload and marker writes it: 0 for
// none (-1), since no payload carries a negative number (CommentEscaper).
// The browser reads it back in one place (policy.js wordLimit).
func WireLimit(ms int64) int64 { return max(ms, 0) }

// signal returns the signal entry [id, TYPE, value] of identity id; kind
// says in the error what holds the value.
func (w writer) signal(kind string, id ID, value any) (any, error) {
	if value == nil { // of interface type: reflect.ValueOf(nil) has no type
		return nil, fmt.Errorf("%s %s: nil is not a value of the reactive vocabulary", kind, id)
	}
	d, encoded, err := encodeTyped(reflect.ValueOf(value))
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", kind, id, err)
	}
	return []any{id.Wire(), d, encoded}, nil
}

// bound returns the entry of the signal c, of identity id, holding value:
// [id, TYPE, value], and its binding (BindingOf) as a fourth member when it
// has one.
func (w writer) bound(c any, id ID, value any) (any, error) {
	entry, err := w.signal("signal", id, value)
	binding := BindingOf(c)
	if err != nil || binding == nil {
		return entry, err
	}
	// The one text of the application's a binding holds is the initial value
	// of URL state, which the signal's value is not when the address has one.
	for _, member := range binding {
		if text, ok := member.(string); ok && !utf8.ValidString(text) {
			return nil, fmt.Errorf("signal %s: its initial value %w", id, ErrNotUTF8)
		}
	}
	return append(entry.([]any), binding), nil
}

// ScalarEntry returns the payload entry of a scalar and its type code.
// Numbers become strings: JSON numbers lose 64-bit integers and have no NaN.
func ScalarEntry(v reflect.Value) (entry any, code string, ok bool) {
	switch v.Kind() {
	case reflect.Bool:
		return v.Bool(), "b", true
	case reflect.String:
		return v.String(), "t", true
	case reflect.Float32, reflect.Float64:
		return FloatEntry(v.Float()), "f", true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), "i", true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10), "i", true
	}
	return nil, "", false
}

// FloatEntry writes f so that JavaScript's Number() reads back exactly f. A
// float32 is written with the digits of its exact float64 value, because the
// browser computes with float64.
func FloatEntry(f float64) string {
	if f == 0 && math.Signbit(f) {
		return "-0" // the text form writes 0, which loses the sign
	}
	return floatText(f)
}
