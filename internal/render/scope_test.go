package render

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestIDForms(t *testing.T) {
	for _, test := range []struct {
		id         ID
		text, wire string
	}{
		{ID{Key: 9, N: 3}, "3", "3"},
		{ID{Key: 9, Instance: "2", N: 0}, "2:0", `"2:0"`},
		{ID{Instance: "2.1.12", N: 40}, "2.1.12:40", `"2.1.12:40"`},
	} {
		wire, err := json.Marshal(test.id.Wire())
		if err != nil || test.id.Text() != test.text || string(wire) != test.wire {
			t.Errorf("%+v: text %q, wire %s (%v); want %q, %s", test.id, test.id.Text(), wire, err, test.text, test.wire)
		}
	}
}

// TestInShard: a page context is outside shards; a shard, a shard nested in
// it and the instance of a render again are inside; a context of another
// render, or none, is outside.
func TestInShard(t *testing.T) {
	rc := &Context{}
	page := With(context.Background(), rc)
	shard, _, err := EnterShard(page, "x.s")
	if err != nil {
		t.Fatal(err)
	}
	nested, _, err := EnterShard(shard, "x.s")
	if err != nil {
		t.Fatal(err)
	}
	other := With(shard, &Context{}) // the shard's scope belongs to rc
	for name, test := range map[string]struct {
		ctx  context.Context
		want bool
	}{
		"page":         {page, false},
		"shard":        {shard, true},
		"nested shard": {nested, true},
		"render again": {ShardScope(page, "2.1", "x.s"), true},
		"other render": {other, false},
		"no render":    {context.Background(), false},
	} {
		if got := InShard(test.ctx); got != test.want {
			t.Errorf("%s: InShard %v, want %v", name, got, test.want)
		}
	}
}

func TestScopes(t *testing.T) {
	rc := &Context{}
	page := With(context.Background(), rc)
	next := func(ctx context.Context) ID {
		_, id := NextID(ctx, "test")
		return id
	}
	enter := func(ctx context.Context, want string) context.Context {
		t.Helper()
		inner, instance, err := EnterShard(ctx, "x.s")
		if err != nil || instance != want {
			t.Fatalf("instance %q, error %v; want %q", instance, err, want)
		}
		return inner
	}
	var got []ID
	got = append(got, next(page))
	one := enter(page, "1")
	got = append(got, next(one), next(one))
	oneOne := enter(one, "1.1")
	got = append(got, next(oneOne), next(one))
	two := enter(page, "2")
	got = append(got, next(two), next(page), next(enter(one, "1.2")))
	want := []ID{{0, "", 0}, {1, "1", 0}, {2, "1", 1}, {3, "1.1", 0}, {4, "1", 2}, {5, "2", 0}, {6, "", 1}, {7, "1.2", 0}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("identities %v, want %v", got, want)
	}

	// A render again of instance 1.1 alone numbers as the page did.
	again := &Context{}
	scoped := ShardScope(With(context.Background(), again), "1.1", "x.s")
	known := again.KnownID("", 4)
	if id := next(scoped); id != (ID{Key: 1, Instance: "1.1", N: 0}) || known != (ID{Key: 0, N: 4}) {
		t.Errorf("render again: %v and %v", id, known)
	}
	if _, instance, _ := EnterShard(scoped, "x.s"); instance != "1.1.1" {
		t.Errorf("nested in a render again: %q", instance)
	}

	// A scope of another render does not count for this one.
	other := With(one, &Context{})
	if id := next(other); id != (ID{}) {
		t.Errorf("another render in a shard's context: %v", id)
	}
}

func TestShardNesting(t *testing.T) {
	ctx := With(context.Background(), &Context{})
	for range 8 {
		var err error
		if ctx, _, err = EnterShard(ctx, "x.s"); err != nil {
			t.Fatal(err)
		}
	}
	if _, instance, err := EnterShard(ctx, "x.s"); err == nil || !strings.Contains(err.Error(), "nest") {
		t.Errorf("ninth level %q: error %v", instance, err)
	}
	page := With(context.Background(), &Context{})
	for range maxShardsPerScope {
		EnterShard(page, "x.s")
	}
	if _, _, err := EnterShard(page, "x.s"); err == nil {
		t.Error("one shard too many in one scope")
	}
}

func TestRestored(t *testing.T) {
	rc := &Context{}
	rc.Restore(map[string]Sent{
		"1:0":   {Type: "i", Value: jsontext.Value(`"3"`)},
		"1:1":   {Type: "t", Value: jsontext.Value(`"x"`)},
		"0":     {Type: "i", Value: jsontext.Value(`"5"`)},
		"1.2:0": {Type: "[t]", Value: jsontext.Value(`["a"]`)},
	})
	type named int
	for _, test := range []struct {
		id   ID
		t    reflect.Type
		want any
	}{
		{ID{Instance: "1", N: 0}, reflect.TypeFor[int](), 3},
		{ID{Instance: "1", N: 0}, reflect.TypeFor[named](), named(3)},
		{ID{Instance: "1.2", N: 0}, reflect.TypeFor[[]string](), []string{"a"}},
		{ID{Instance: "1", N: 1}, reflect.TypeFor[int](), nil},    // another type
		{ID{Instance: "1", N: 2}, reflect.TypeFor[int](), nil},    // not sent
		{ID{N: 0}, reflect.TypeFor[int](), nil},                   // outside shards
		{ID{Instance: "1", N: 0}, reflect.TypeFor[func()](), nil}, // no descriptor
	} {
		v, ok := rc.Restored(test.id, test.t)
		if (test.want == nil) == ok || (ok && !reflect.DeepEqual(v.Interface(), test.want)) {
			t.Errorf("%v as %s: %v, %v; want %v", test.id, test.t, v, ok, test.want)
		}
	}
	if _, ok := (&Context{}).Restored(ID{Instance: "1"}, reflect.TypeFor[int]()); ok {
		t.Error("restored without a request")
	}
}

// wideStruct has one field more than a shard request carries in a struct.
type wideStruct struct{ F00, F01, F02, F03, F04, F05, F06, F07, F08, F09, F10, F11, F12, F13, F14, F15, F16, F17, F18, F19, F20, F21, F22, F23, F24, F25, F26, F27, F28, F29, F30, F31, F32, F33, F34, F35, F36, F37, F38, F39, F40, F41, F42, F43, F44, F45, F46, F47, F48, F49, F50, F51, F52, F53, F54, F55, F56, F57, F58, F59, F60, F61, F62, F63, F64 int }

// mustPanicWith runs f and requires a panic whose message holds every one
// of wants.
func mustPanicWith(t *testing.T, what string, f func(), wants ...string) {
	t.Helper()
	defer func() {
		t.Helper()
		p := recover()
		if p == nil {
			t.Errorf("%s: no panic", what)
			return
		}
		for _, want := range wants {
			if !strings.Contains(fmt.Sprint(p), want) {
				t.Errorf("%s: panic %q does not hold %q", what, p, want)
			}
		}
	}()
	f()
}

// Inside a shard, State refuses what a shard request could not carry back;
// outside shards nothing is limited.
func TestNextStateLimits(t *testing.T) {
	page := With(context.Background(), &Context{})
	one, _, _ := EnterShard(page, "x.s")
	long := reflect.StructOf([]reflect.StructField{{Name: "A" + strings.Repeat("a", maxDescriptorLength), Type: reflect.TypeFor[int]()}})
	for range 5000 {
		NextState(page, reflect.TypeFor[int]())
	}
	NextState(page, reflect.TypeFor[wideStruct]())
	NextState(page, long)
	mustPanicWith(t, "65 fields", func() { NextState(one, reflect.TypeFor[wideStruct]()) }, "render.wideStruct", "64 fields", "instance 1")
	mustPanicWith(t, "long descriptor", func() { NextState(one, reflect.TypeFor[[]struct{ X []string }]()); NextState(one, long) }, "4096 bytes")
	// A type the codec cannot carry could never keep its value: refused,
	// as a marker that captured it would be (fix-shard-state-travels).
	for _, typ := range []reflect.Type{
		reflect.TypeFor[func()](), reflect.TypeFor[int64](), reflect.TypeFor[map[string]int](), reflect.TypeFor[*[]int](),
		reflect.TypeFor[any](), reflect.TypeFor[struct {
			A int `json:"a"`
		}](), reflect.TypeFor[struct{ a int }](), reflect.TypeFor[struct{ wideStruct }](),
	} {
		NextState(page, typ) // outside shards nothing is sent
		mustPanicWith(t, typ.String(), func() { NextState(one, typ) }, "rx.State: signal 1:", "of type "+typ.String()+" in shard instance 1: ", "a shard request sends this signal back and could not carry it")
	}
	mustPanicWith(t, "int64", func() { NextState(one, reflect.TypeFor[int64]()) }, "use int and convert")

	// The count covers the shards nested in a scope: the browser sends
	// their signals with the outer shard's request.
	two, _, _ := EnterShard(page, "x.s")
	nested, _, _ := EnterShard(two, "x.s")
	for range MaxScopedSignals - 1 {
		NextState(nested, reflect.TypeFor[int]())
	}
	NextState(two, reflect.TypeFor[int]())
	mustPanicWith(t, "one signal too many", func() { NextState(nested, reflect.TypeFor[int]()) }, "instance 2 ", "4096")
	// Derived values are not sent back and are not counted.
	NextID(two, "test")
}

// A sent value that does not decode, which ValidValue would have refused,
// leaves the signal at its initial value and is reported, never a panic.
func TestRestoredNeverPanics(t *testing.T) {
	rc := &Context{}
	rc.Restore(map[string]Sent{"1:0": {Type: "i", Value: jsontext.Value(`"x"`)}, "1:1": {Type: "i", Value: jsontext.Value(`"2"`)}})
	if err := rc.RestoreError(); err != nil {
		t.Fatalf("an error before any signal asked: %v", err)
	}
	if v, ok := rc.Restored(ID{Instance: "1", N: 1}, reflect.TypeFor[int]()); !ok || v.Int() != 2 {
		t.Errorf("good value: %v %v", v, ok)
	}
	if _, ok := rc.Restored(ID{Instance: "1", N: 0}, reflect.TypeFor[int]()); ok {
		t.Error("a value that does not decode was restored")
	}
	if err := rc.RestoreError(); err == nil || !strings.Contains(err.Error(), "signal 1:0") {
		t.Errorf("RestoreError: %v", err)
	}
}

// Of several sent values that do not decode, RestoreError reports the one
// with the smallest key in byte order, every time.
func TestRestoreErrorIsTheSmallestKey(t *testing.T) {
	rc := &Context{}
	sent := map[string]Sent{}
	for n := range 20 {
		sent[fmt.Sprint("1:", n)] = Sent{Type: "i", Value: jsontext.Value(`"x"`)}
	}
	rc.Restore(sent)
	for n := range 20 {
		rc.Restored(ID{Instance: "1", N: n}, reflect.TypeFor[int]())
	}
	for range 50 {
		if err := rc.RestoreError(); err == nil || !strings.HasPrefix(err.Error(), "signal 1:0:") {
			t.Fatalf("RestoreError: %v, want the failure of 1:0", err)
		}
	}
}

// TestShardScopeNames: ShardIn names the shard of the scope; only the
// instance of a render again is the requested one, not a shard placed in
// it, and the page is in no shard.
func TestShardScopeNames(t *testing.T) {
	page := With(context.Background(), &Context{})
	placed, _, _ := EnterShard(page, "x.placed")
	again := ShardScope(page, "2", "x.again")
	nested, _, _ := EnterShard(again, "x.nested")
	for what, tc := range map[string]struct {
		ctx       context.Context
		name      string
		requested bool
	}{
		"page":      {page, "", false},
		"placed":    {placed, "x.placed", false},
		"again":     {again, "x.again", true},
		"nested":    {nested, "x.nested", false},
		"no render": {context.Background(), "", false},
	} {
		if name, requested := ShardIn(tc.ctx); name != tc.name || requested != tc.requested {
			t.Errorf("%s: ShardIn = %q %v, want %q %v", what, name, requested, tc.name, tc.requested)
		}
	}
}
