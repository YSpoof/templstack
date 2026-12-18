package rx_test

import (
	"context"
	"encoding/json/jsontext"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// Requirement "Declaring storage signals": the server holds initial, and
// every entry carries the binding [KIND, KEY].
func TestStorageEntriesCarryTheBinding(t *testing.T) {
	ctx := pageAt("/")
	favs := rx.LocalStorage(ctx, "te2:favorites", []string{})
	flag := rx.SessionStorage(ctx, "seen", false)
	if len(favs.Get()) != 0 || flag.Get() {
		t.Errorf("values %v, %v", favs.Get(), flag.Get())
	}
	for _, c := range []struct {
		signal any
		want   string
	}{
		{favs, `[[0,"[t]",[],["l","te2:favorites"]]]`},
		{flag, `[[1,"b",false,["t","seen"]]]`},
	} {
		items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", c.signal).Items()
		if want := irender.Marker(ctx, "b title "+c.want); len(items) != 2 || items[1].Value != want {
			t.Errorf("got %v, want %q", items, want)
		}
	}
}

// Requirement "One signal per key": declarations that agree are one signal
// in the browser; within one render they must agree.
func TestStorageDeclarations(t *testing.T) {
	ctx := pageAt("/")
	rx.LocalStorage(ctx, "n", 1)
	rx.LocalStorage(ctx, "n", 1)
	rx.SessionStorage(ctx, "n", "another area")
	for _, c := range []struct {
		name string
		f    func(ctx context.Context)
		want string
	}{
		{"another initial", func(ctx context.Context) { rx.LocalStorage(ctx, "n", 1); rx.LocalStorage(ctx, "n", 2) }, `LocalStorage: key "n" declared in this render with another type or initial value`},
		{"another type", func(ctx context.Context) { rx.SessionStorage(ctx, "n", 1); rx.SessionStorage(ctx, "n", "1") }, `SessionStorage: key "n" declared in this render with another type or initial value`},
		{"cannot travel", func(ctx context.Context) { rx.LocalStorage(ctx, "m", map[string]int{}) }, `LocalStorage: key "m": `},
		{"too long", func(ctx context.Context) { rx.LocalStorage(ctx, "big", strings.Repeat("a", irender.StoredBytes)) }, `LocalStorage: key "big": its initial value is longer than 65536 bytes`},
		{"key rule", func(ctx context.Context) { rx.SessionStorage(ctx, "templstack:x", 0) }, `SessionStorage: key "templstack:x" is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack`},
		{"empty key", func(ctx context.Context) { rx.LocalStorage(ctx, "", 0) }, `LocalStorage: key "" is not`},
		{"computed key, too long", func(ctx context.Context) { rx.LocalStorage(ctx, "lead:sent:"+strings.Repeat("7", 60), false) }, `LocalStorage: key "lead:sent:7777`},
		{"computed key, another type", func(ctx context.Context) {
			suffix := ""
			rx.LocalStorage(ctx, "n", 0)
			rx.LocalStorage(ctx, "n"+suffix, "")
		}, `LocalStorage: key "n" declared in this render with another type or initial value`},
		{"set on the server", func(ctx context.Context) { rx.SessionStorage(ctx, "n", 0).Set(1) }, `rx.Signal.Set: storage signal "n": the server cannot write the browser's storage`},
		{"cannot travel, in a shard", func(ctx context.Context) {
			rx.LocalStorage(irender.ShardScope(ctx, "1", "x.s"), "k", map[string]int{})
		}, `LocalStorage: key "k": `},
	} {
		if got := mustPanic(t, func() { c.f(pageAt("/")) }); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}

// Requirement "Declaring memory signals": Memory is a storage kind of its
// own, m, with the key rule, the type rules and the agreement of the other
// two; a key of Memory and the same key of SessionStorage are two signals.
func TestMemoryDeclarations(t *testing.T) {
	ctx := pageAt("/")
	playing := rx.Memory(ctx, "playing", "")
	rx.Memory(ctx, "playing", "")
	rx.SessionStorage(ctx, "playing", 0)
	rx.LocalStorage(ctx, "playing", false)
	if playing.Get() != "" {
		t.Errorf("value %q", playing.Get())
	}
	items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", playing).Items()
	if want := irender.Marker(ctx, `b title [[0,"t","",["m","playing"]]]`); len(items) != 2 || items[1].Value != want {
		t.Errorf("got %v, want %q", items, want)
	}
	for _, c := range []struct {
		name string
		f    func(ctx context.Context)
		want string
	}{
		{"another initial", func(ctx context.Context) { rx.Memory(ctx, "n", 1); rx.Memory(ctx, "n", 2) }, `Memory: key "n" declared in this render with another type or initial value`},
		{"another type", func(ctx context.Context) { rx.Memory(ctx, "n", 1); rx.Memory(ctx, "n", "1") }, `Memory: key "n" declared in this render with another type or initial value`},
		{"cannot travel", func(ctx context.Context) { rx.Memory(ctx, "m", map[string]int{}) }, `Memory: key "m": `},
		{"too long", func(ctx context.Context) { rx.Memory(ctx, "big", strings.Repeat("a", irender.StoredBytes)) }, `Memory: key "big": its initial value is longer than 65536 bytes`},
		{"key rule", func(ctx context.Context) { rx.Memory(ctx, "templstack:x", 0) }, `Memory: key "templstack:x" is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack`},
		{"computed key, another type", func(ctx context.Context) {
			suffix := ""
			rx.Memory(ctx, "n", 0)
			rx.Memory(ctx, "n"+suffix, "")
		}, `Memory: key "n" declared in this render with another type or initial value`},
		{"set on the server", func(ctx context.Context) { rx.Memory(ctx, "n", 0).Set(1) }, `rx.Signal.Set: storage signal "n": the server cannot write the browser's storage`},
	} {
		if got := mustPanic(t, func() { c.f(pageAt("/")) }); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}

// A key computed from a request can be of any length: the panic prints only
// its start.
func TestStorageLongKeyMessage(t *testing.T) {
	got := mustPanic(t, func() { rx.LocalStorage(pageAt("/"), strings.Repeat("a", 100_000), 0) })
	if !strings.HasPrefix(got, `LocalStorage: key "aaaa`) || len(got) >= 400 {
		t.Errorf("panic of %d bytes: %.200s", len(got), got)
	}
}

// Requirement "Storage signals as shard arguments": a storage signal of a
// shard scope is not in the table unless a marker captures it, and a value
// a request sent for its identity is not taken.
func TestStorageNotHeldNorRestored(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	rc := irender.From(ctx)
	rc.KeepTable()
	rc.Restore(map[string]irender.Sent{"1:0": {Type: "[t]", Value: jsontext.Value(`["forged"]`)}})
	favs := rx.LocalStorage(irender.ShardScope(ctx, "1", "x.s"), "favs", []string{})
	if len(favs.Get()) != 0 {
		t.Errorf("restored from the request: %v", favs.Get())
	}
	if table := rc.SignalTable(); strings.Contains(table, `"1:0"`) {
		t.Errorf("held in the table: %s", table)
	}
}
