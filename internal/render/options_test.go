package render

import (
	"slices"
	"testing"
	"time"
)

// The option rules of handler and model markers, checked against the table
// the runtime reads too (browser/testdata/markers.json; the browser side:
// browser/test/shared.test.mjs).
func TestSharedOptions(t *testing.T) {
	var table struct {
		Kinds          []sharedCase `json:"kinds"`
		HandlerOptions []sharedCase `json:"handlerOptions"`
		ModelOptions   []sharedCase `json:"modelOptions"`
		Triggers       []sharedCase `json:"triggers"`
		SignalBindings []sharedCase `json:"signalBindings"`
	}
	readShared(t, "markers.json", &table)
	// The server writes the bindings q (URL state), s (snapshots), l and t
	// (storage); the browser's test checks every row against the runtime.
	for _, kind := range []string{"q", "s", "l", "t"} {
		if !slices.Contains(table.SignalBindings, sharedCase{Value: kind, Valid: true}) {
			t.Errorf("signalBindings: the server writes %s, which the table does not accept", kind)
		}
	}
	if len(table.HandlerOptions) < 40 || len(table.ModelOptions) < 10 {
		t.Fatalf("too few cases: %d, %d", len(table.HandlerOptions), len(table.ModelOptions))
	}
	for _, c := range table.HandlerOptions {
		kind, options, _ := cutSpace(c.Value)
		if err := ValidHandlerOptions(kind, options); (err == nil) != c.Valid {
			t.Errorf("handler options %q: %v, want valid %v", c.Value, err, c.Valid)
		}
	}
	if len(table.Triggers) < 20 {
		t.Fatalf("too few trigger cases: %d", len(table.Triggers))
	}
	for _, c := range table.Triggers {
		if err := ValidTrigger(c.Value); (err == nil) != c.Valid {
			t.Errorf("trigger %q: %v, want valid %v", c.Value, err, c.Valid)
		}
	}
	for _, c := range table.ModelOptions {
		if err := ValidModelOptions(c.Value); (err == nil) != c.Valid {
			t.Errorf("model options %q: %v, want valid %v", c.Value, err, c.Valid)
		}
	}
}

func cutSpace(s string) (before, after string, found bool) {
	for i := range len(s) {
		if s[i] == ' ' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

func TestCanonicalKeys(t *testing.T) {
	for _, c := range []struct {
		keys []string
		want string
	}{
		{[]string{"enter"}, "enter"},
		{[]string{"shift", "enter"}, "shift+enter"},
		{[]string{"s", "meta", "ctrl"}, "ctrl+meta+s"},
		{[]string{"alt", "shift", "ctrl", "meta", "f1"}, "ctrl+alt+shift+meta+f1"},
	} {
		got, err := CanonicalKeys(c.keys)
		if err != nil || got != c.want {
			t.Errorf("CanonicalKeys(%q) = %q, %v; want %q", c.keys, got, err, c.want)
		}
		if ValidHandlerOptions("e", "keys:"+got) != nil {
			t.Errorf("keys:%s is refused", got)
		}
	}
	for _, keys := range [][]string{nil, {"ctrl"}, {"a", "b"}, {"ctrl", "ctrl", "a"}, {"Enter"}, {"?"}, {"return"}} {
		if got, err := CanonicalKeys(keys); err == nil {
			t.Errorf("CanonicalKeys(%q) = %q, want an error", keys, got)
		}
	}
}

func TestDelayText(t *testing.T) {
	for d, want := range map[time.Duration]string{time.Millisecond: "1", 300 * time.Millisecond: "300", time.Hour: "3600000"} {
		if got, err := DelayText(d); err != nil || got != want {
			t.Errorf("DelayText(%v) = %q, %v", d, got, err)
		}
	}
	for _, d := range []time.Duration{0, -time.Millisecond, 1500 * time.Microsecond, time.Hour + time.Millisecond} {
		if _, err := DelayText(d); err == nil {
			t.Errorf("DelayText(%v) has no error", d)
		}
	}
}
