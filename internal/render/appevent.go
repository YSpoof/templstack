package render

import (
	"fmt"
	"strconv"
	"strings"
)

// Application events (add-app-events): the events rx.Dispatch and
// ui.Cx.Emit send. browser/testdata/procedures.json pins the rule and the
// limits for server and browser (isAppEvent and the header parser of
// browser/appEvents.js).
const (
	// MaxAppEventName is the length of a name in bytes.
	MaxAppEventName = 64
	// MaxAppEvents is the number of events one answer may emit.
	MaxAppEvents = 8
	// MaxDetailBytes is the length of a detail in bytes of UTF-8.
	MaxDetailBytes = 256
	// MaxEmitHeader is the length of the emit header's value in bytes.
	MaxEmitHeader = 4096
)

// AppEventRule is the rule of ValidAppEvent, for messages.
const AppEventRule = "an application event name is a valid event name of at most 64 bytes that holds - : or . and does not start with templstack:"

// ValidAppEvent reports whether name may be the name of an application
// event: a valid event name (ValidEventName) of at most MaxAppEventName
// bytes holding at least one of - : and . and not starting with
// "templstack:" in any case. Every event of a browser specification is
// letters only, and the framework's own events (templstack:navigate) have
// that prefix, so an application event is never taken for either.
func ValidAppEvent(name string) bool {
	return len(name) <= MaxAppEventName && ValidEventName(name) && strings.ContainsAny(name, "-:.") &&
		!strings.HasPrefix(strings.ToLower(name), frameworkEvents)
}

// frameworkEvents is the prefix of the events the runtime dispatches.
const frameworkEvents = "templstack:"

// AppEvent is one emitted event.
type AppEvent struct{ Name, Detail string }

// EmitHeader returns the value of the emit header for events: a JSON array
// of [name, detail] pairs in printable ASCII, every other character escaped
// as \uXXXX. A detail that is not valid UTF-8 has each invalid sequence
// replaced by U+FFFD. It fails, without the detail in its message, for a
// name the rule refuses and for a broken limit.
func EmitHeader(events []AppEvent) (string, error) {
	if len(events) > MaxAppEvents {
		return "", fmt.Errorf("%d events, over the limit of %d", len(events), MaxAppEvents)
	}
	var b strings.Builder
	b.WriteByte('[')
	for i, e := range events {
		if !ValidAppEvent(e.Name) {
			return "", fmt.Errorf("event %q refused: %s", e.Name, AppEventRule)
		}
		detail := strings.ToValidUTF8(e.Detail, "�")
		if len(detail) > MaxDetailBytes {
			return "", fmt.Errorf("event %q: a detail of %d bytes, over the limit of %d", e.Name, len(detail), MaxDetailBytes)
		}
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('[')
		writeASCIIString(&b, e.Name)
		b.WriteByte(',')
		writeASCIIString(&b, detail)
		b.WriteByte(']')
	}
	b.WriteByte(']')
	if b.Len() > MaxEmitHeader {
		return "", fmt.Errorf("an emit header of %d bytes, over the limit of %d", b.Len(), MaxEmitHeader)
	}
	return b.String(), nil
}

// writeASCIIString writes s, valid UTF-8, as a JSON string of printable
// ASCII.
func writeASCIIString(b *strings.Builder, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r >= 0x20 && r < 0x7f:
			b.WriteRune(r)
		case r > 0xffff:
			r -= 0x10000
			writeEscape(b, 0xd800+(r>>10))
			writeEscape(b, 0xdc00+(r&0x3ff))
		default:
			writeEscape(b, r)
		}
	}
	b.WriteByte('"')
}

func writeEscape(b *strings.Builder, unit rune) {
	hex := strconv.FormatInt(int64(unit), 16)
	b.WriteString(`\u` + strings.Repeat("0", 4-len(hex)) + hex)
}
