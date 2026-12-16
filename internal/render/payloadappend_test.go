package render

import (
	"encoding/json/v2"
	"fmt"
	"math"
	"strings"
	"testing"
)

// payloadBefore is Payload as it was before it appended the common
// entries: every payload went through json.Marshal. TestPayloadSameAsBefore
// compares the two.
func payloadBefore(rc *Context, captures []any) (string, error) {
	w := writer{rc: rc, seen: map[int]bool{}}
	entries := make([]any, len(captures))
	for i, c := range captures {
		entry, err := w.entry(c)
		if err != nil {
			return "", fmt.Errorf("capture %d: %w", i, err)
		}
		entries[i] = entry
	}
	payload, err := json.Marshal(entries, json.Deterministic(true))
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

type (
	fakeProc  string
	fakeShard string
	fakeRef   ID
)

// withProcFakes makes the writer's hooks take fakeProc, fakeShard and
// fakeRef for procedures, shards and element references; a procedure's
// policy is the text after a space in its name, and one ending in
// "restart" restarts.
func withProcFakes(t *testing.T) {
	t.Helper()
	oldProc, oldPolicy, oldRestarts, oldShard, oldRef := ProcOf, ProcPolicy, StreamRestarts, ShardOf, RefOf
	t.Cleanup(func() {
		ProcOf, ProcPolicy, StreamRestarts, ShardOf, RefOf = oldProc, oldPolicy, oldRestarts, oldShard, oldRef
	})
	ProcOf = func(c any) (string, bool) { p, ok := c.(fakeProc); return string(p), ok }
	ProcPolicy = func(name string) string { _, policy, _ := strings.Cut(name, " "); return policy }
	StreamRestarts = func(name string) bool { return strings.HasSuffix(name, "restart") }
	ShardOf = func(c any) (string, bool) { s, ok := c.(fakeShard); return string(s), ok }
	RefOf = func(c any) (ID, bool) { r, ok := c.(fakeRef); return ID(r), ok }
}

// Payload writes the bytes it wrote when every payload went through
// json.Marshal, and refuses what it refused with the same error: for plain
// values of every kind, signals with and without bindings, derived values
// (repeated: the second is [id, "="]), procedures, shards, references and
// forms, inline and in a render that keeps a table; and for an ill-formed
// string in a binding, which json.Marshal refuses.
func TestPayloadSameAsBefore(t *testing.T) {
	withFakes(t, map[int]any{1: 7, 2: []string{"a\u2028", "<b>"}, 3: math.Copysign(0, -1), 4: "x", 5: nil})
	withProcFakes(t)
	signal := &fakeSignal{id: ID{Key: 1, N: 1}}
	list := &fakeSignal{id: ID{Key: 2, Instance: "sh1", N: 2}, binding: []any{"q", "list", "x\"y"}}
	flag := &fakeSignal{id: ID{Key: 1, N: 1}, binding: []any{"q", "on", true, "flag"}}
	stored := &fakeSignal{id: ID{Key: 4, N: 4}, binding: []any{"l", "key"}}
	badKey := &fakeSignal{id: ID{Key: 4, N: 4}, binding: []any{"q", "k", "\xff"}}
	nilSignal := &fakeSignal{id: ID{Key: 5, N: 5}}
	derived := &fakeDerived{id: ID{Key: 3, N: 3}, ref: "ab.2", captures: []any{signal, 5, "c"}}
	plain := &fakeDerived{id: ID{Key: 1, N: 1}}
	payloads := [][]any{
		{}, {1000}, {signal}, {list, signal}, {flag}, {stored}, {badKey}, {nilSignal}, {nil},
		{derived, derived, signal}, {plain}, {&fakeDerived{id: ID{Key: 3, N: 3}, ref: "ab.3", captures: []any{derived, derived}}},
		{fakeProc("save"), fakeProc("save queue"), fakeProc("feed restart"), fakeProc("feed latest restart")},
		{fakeShard("cart"), fakeRef(ID{N: 9}), fakeRef(ID{Instance: "sh2", N: 1})},
		{FormCapture{Name: "f"}, FormCapture{Name: "g", Key: "k1", Errors: map[string]string{"b": "<x>", "a": "y"}}},
		{int64(1)}, {map[string]int{}},
	}
	for _, v := range encodeValues() {
		payloads = append(payloads, []any{v, signal})
	}
	for _, table := range []bool{false, true} {
		for _, captures := range payloads {
			var rcBefore, rcAfter *Context
			if table {
				rcBefore, rcAfter = tableRender(t), tableRender(t)
			}
			want, wantErr := payloadBefore(rcBefore, captures)
			got, err := rcAfter.Payload(captures)
			if got != want || fmt.Sprint(err) != fmt.Sprint(wantErr) {
				t.Errorf("table %v, %#v:\n got %s, %v\nwant %s, %v", table, captures, got, err, want, wantErr)
			}
			if table && rcAfter.SignalTable() != rcBefore.SignalTable() {
				t.Errorf("table of %#v:\n got %s\nwant %s", captures, rcAfter.SignalTable(), rcBefore.SignalTable())
			}
		}
	}
}

// The payload of a binding that captures an int allocates its entries,
// the encoded int and the text, not a marshaling of the list.
func TestPayloadAllocations(t *testing.T) {
	captures := []any{1000}
	if n := testing.AllocsPerRun(100, func() { Payload(captures) }); n > 5 {
		t.Errorf("%v allocations", n)
	}
}
