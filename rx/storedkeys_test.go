package rx_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx"
)

// Every shape of key outside the storage key rule panics in each
// constructor when the package starts, with the constructor's own name: too
// long by one byte, a character outside the rule, a first character that is
// no ASCII letter, the framework's prefix in any case. A key of 64 bytes,
// the rule's limit, and the characters the rule names do not.
func TestStoredConstructorKeyShapes(t *testing.T) {
	constructors := map[string]func(key string){
		"NewMemoryState":    func(key string) { rx.NewMemoryState(key, 0) },
		"NewLocalState":     func(key string) { rx.NewLocalState(key, 0) },
		"NewSessionState":   func(key string) { rx.NewSessionState(key, 0) },
		"NewBroadcastState": func(key string) { rx.NewBroadcastState(key, 0) },
	}
	bad := map[string]string{
		"65 bytes":          "a" + strings.Repeat("b", 64),
		"space":             "a b",
		"slash":             "a/b",
		"accent":            "café",
		"newline":           "a\nb",
		"digit first":       "1st",
		"colon first":       ":a",
		"dot first":         ".a",
		"prefix":            "templstack",
		"prefix capitals":   "TemplStack.x",
		"prefix with colon": "templstack:count",
	}
	good := map[string]string{
		"64 bytes":    "a" + strings.Repeat("b", 63),
		"characters":  "aZ09._:-",
		"inside":      "my-templstack",
		"prefix like": "templ",
	}
	for name, ctor := range constructors {
		for shape, key := range bad {
			got := mustPanic(t, func() { ctor(key) })
			if !strings.HasPrefix(got, name+": key ") || !strings.Contains(got, "is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack") {
				t.Errorf("%s, %s: panic %q", name, shape, got)
			}
		}
		for _, key := range good {
			ctor(key) // must not panic
		}
	}
}
