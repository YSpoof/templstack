package rx_test

import (
	"context"
	"encoding/json/jsontext"
	"reflect"
	"testing"

	wire "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

func TestShardHooks(t *testing.T) {
	if value, ok := wire.SignalType(reflect.TypeFor[rx.Signal[[]string]]()); !ok || value != reflect.TypeFor[[]string]() {
		t.Errorf("SignalType of a signal: %v, %v", value, ok)
	}
	for _, other := range []reflect.Type{reflect.TypeFor[rx.Computed[int]](), reflect.TypeFor[int](), reflect.TypeFor[any](), reflect.TypeFor[rx.Event]()} {
		if _, ok := wire.SignalType(other); ok {
			t.Errorf("SignalType accepted %s", other)
		}
	}
	if !wire.DerivedType(reflect.TypeFor[rx.Computed[string]]()) || wire.DerivedType(reflect.TypeFor[rx.Signal[int]]()) || wire.DerivedType(reflect.TypeFor[any]()) {
		t.Error("DerivedType tells derived values wrongly")
	}

	ctx := ui.NewContext(context.Background())
	rc := wire.From(ctx)
	id := rc.KnownID("1.2", 4)
	made := wire.MakeSignal(reflect.TypeFor[rx.Signal[int]](), rc, id, reflect.ValueOf(7)).Interface().(rx.Signal[int])
	if got, value, ok := wire.SignalOf(made); !ok || got != id || value != 7 || made.Get() != 7 {
		t.Errorf("MakeSignal: %v %v %v", got, value, ok)
	}
	if wire.OwnerOf(made) != rc || wire.OwnerOf(rx.Derived(ctx, 1)) != rc || wire.OwnerOf(7) != nil {
		t.Error("OwnerOf names the wrong render")
	}
}

// State in a shard's scope takes the sent value when the types agree;
// Derived shares the scope's numbering.
func TestStateRestored(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	rc := wire.From(ctx)
	rc.Restore(map[string]wire.Sent{
		"1:0": {Type: "i", Value: jsontext.Value(`"3"`)},
		"1:2": {Type: "i", Value: jsontext.Value(`"9"`)},
	})
	page := rx.State(ctx, 1)
	scoped := wire.ShardScope(ctx, "1", "x.s")
	counter := rx.State(scoped, 0)
	twice := rx.Derived(scoped, counter.Get()*2)
	label := rx.State(scoped, "x") // "1:2" was sent as an int
	if page.Get() != 1 || counter.Get() != 3 || label.Get() != "x" {
		t.Errorf("values %d, %d, %q", page.Get(), counter.Get(), label.Get())
	}
	ids := []string{}
	for _, c := range []any{page, counter, label} {
		id, _, _ := wire.SignalOf(c)
		ids = append(ids, id.Text())
	}
	id, _, _, _, _ := wire.DerivedOf(twice)
	if want := []string{"0", "1:0", "1:2"}; !reflect.DeepEqual(ids, want) || id.Text() != "1:1" {
		t.Errorf("identities %v and %s, want %v and 1:1", ids, id, want)
	}
}
