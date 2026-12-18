package ui

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
)

// shardNames makes shard names unique per registration, so tests that
// register shards run again in one process (-count=2).
var shardNames atomic.Int64

func uniqueShardName(prefix string) string {
	return fmt.Sprintf("uiShardTest.%s.%d", prefix, shardNames.Add(1))
}

// mustPanic runs f and requires a panic whose message holds every one of
// wants; it returns the message.
func mustPanic(t *testing.T, what string, f func(), wants ...string) (message string) {
	t.Helper()
	defer func() {
		t.Helper()
		p := recover()
		if p == nil {
			t.Errorf("%s: no panic", what)
			return
		}
		message = fmt.Sprint(p)
		for _, want := range wants {
			if !strings.Contains(message, want) {
				t.Errorf("%s: panic %q does not hold %q", what, message, want)
			}
		}
	}()
	f()
	return ""
}

type unexportedField struct{ n int }

func TestShardRegistrationRefuses(t *testing.T) {
	refused := []struct {
		what  string
		fn    any
		wants []string
	}{
		{"slice", func(a []int) templ.Component { return nil }, []string{"argument 1", "[]int", "slice"}},
		{"derived value", func(n int, c rx.Computed[int]) templ.Component { return nil }, []string{"argument 2", "rx.Computed[int]", "derived value"}},
		{"map", func(m map[string]int) templ.Component { return nil }, []string{"argument 1", "map[string]int"}},
		{"channel", func(c chan int) templ.Component { return nil }, []string{"argument 1", "chan int"}},
		{"function", func(f func()) templ.Component { return nil }, []string{"argument 1", "func()"}},
		{"int64", func(n int64) templ.Component { return nil }, []string{"argument 1", "int64", "use int and convert at the boundary, as int(id)"}},
		{"uint64", func(n uint64) templ.Component { return nil }, []string{"argument 1", "uint64", "use int and convert at the boundary, as int(id)"}},
		{"signal of a uint64", func(s rx.Signal[uint64]) templ.Component { return nil }, []string{"argument 1", "rx.Signal[uint64]", "use int and convert at the boundary, as int(id)"}},
		{"unexported field", func(u unexportedField) templ.Component { return nil }, []string{"argument 1", "unexportedField"}},
		{"signal of a channel", func(s rx.Signal[chan int]) templ.Component { return nil }, []string{"argument 1", "rx.Signal[chan int]", "signal"}},
		{"signal of a map", func(a int, b string, s rx.Signal[map[string]int]) templ.Component { return nil }, []string{"argument 3", "rx.Signal[map[string]int]"}},
		{"event", func(e rx.Event) templ.Component { return nil }, []string{"argument 1", "rx.Event"}},
	}
	for _, test := range refused {
		name := uniqueShardName("refused")
		mustPanic(t, test.what, func() { registerShard(name, test.fn, nil) }, append([]string{name}, test.wants...)...)
		if lookupShard(name) != nil {
			t.Errorf("%s: the refused shard was registered", test.what)
		}
	}
	mustPanic(t, "bad name", func() { NewShard0("bad name", func() templ.Component { return nil }) }, `"bad name"`, "invalid")
	mustPanic(t, "slash in name", func() { NewShard0("a/b", func() templ.Component { return nil }) }, `"a/b"`, "invalid")
	mustPanic(t, "empty name", func() { NewShard0("", func() templ.Component { return nil }) }, "invalid")
	nilName := uniqueShardName("nil")
	mustPanic(t, "nil function", func() { NewShard0(nilName, nil) }, nilName, "nil function")
}

func TestShardDuplicateName(t *testing.T) {
	name := uniqueShardName("twice")
	NewShard0(name, func() templ.Component { return nil })
	mustPanic(t, "duplicate", func() { NewShard1(name, func(n int) templ.Component { return nil }) }, name, "twice")
}

type shardScore int

type shardForm struct {
	Name string
	Tags []string
}

func TestShardRegistrationAccepts(t *testing.T) {
	tests := []struct {
		fn   any
		want []shardParam
	}{
		{func() templ.Component { return nil }, []shardParam{}},
		{func(n int, f float64, s string) templ.Component { return nil }, []shardParam{
			{typ: reflect.TypeFor[int](), value: reflect.TypeFor[int](), descriptor: "i"},
			{typ: reflect.TypeFor[float64](), value: reflect.TypeFor[float64](), descriptor: "f"},
			{typ: reflect.TypeFor[string](), value: reflect.TypeFor[string](), descriptor: "t"},
		}},
		{func(b bool, n shardScore, p shardForm) templ.Component { return nil }, []shardParam{
			{typ: reflect.TypeFor[bool](), value: reflect.TypeFor[bool](), descriptor: "b"},
			{typ: reflect.TypeFor[shardScore](), value: reflect.TypeFor[shardScore](), descriptor: "i"},
			{typ: reflect.TypeFor[shardForm](), value: reflect.TypeFor[shardForm](), descriptor: "{Name:t,Tags:[t]}"},
		}},
		{func(q rx.Signal[string], l rx.Signal[[]int], p rx.Signal[shardForm]) templ.Component { return nil }, []shardParam{
			{typ: reflect.TypeFor[rx.Signal[string]](), signal: true, value: reflect.TypeFor[string](), descriptor: "t"},
			{typ: reflect.TypeFor[rx.Signal[[]int]](), signal: true, value: reflect.TypeFor[[]int](), descriptor: "[i]"},
			{typ: reflect.TypeFor[rx.Signal[shardForm]](), signal: true, value: reflect.TypeFor[shardForm](), descriptor: "{Name:t,Tags:[t]}"},
		}},
	}
	for i, test := range tests {
		name := uniqueShardName("accepted")
		registerShard(name, test.fn, nil)
		sh := lookupShard(name)
		if sh == nil {
			t.Fatalf("%d: not registered", i)
		}
		if !reflect.DeepEqual(sh.params, test.want) {
			t.Errorf("%d: params %+v, want %+v", i, sh.params, test.want)
		}
	}
	// The typed constructors register the same way.
	s1 := NewShard1(uniqueShardName("one"), func(q rx.Signal[shardScore]) templ.Component { return nil })
	s3 := NewShard3(uniqueShardName("three"), func(a int, b string, c rx.Signal[bool]) templ.Component { return nil })
	if lookupShard(s1.name) == nil || len(lookupShard(s3.name).params) != 3 {
		t.Error("NewShard1 or NewShard3 did not register")
	}
}

// withTokens switches render.MarkerTokens for the rest of the test. Tests
// that use it must not run in parallel: the switch is package state.
func withTokens(t *testing.T, on bool) {
	t.Helper()
	old := render.MarkerTokens
	render.MarkerTokens = on
	t.Cleanup(func() { render.MarkerTokens = old })
}

// renderIn renders c with ctx and returns its HTML.
func renderIn(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Scenario "First render": the content between the two comments, which name
// the shard, its instance and its arguments.
func TestShardComponentWritesComments(t *testing.T) {
	var got []any
	name := uniqueShardName("placed")
	plain := NewShard2(name, func(n int, label string) templ.Component {
		got = append(got, n, label)
		return text(fmt.Sprintf("<li>%s %d</li>", label, n))
	})
	signalName := uniqueShardName("placedSignal")
	withSignal := NewShard2(signalName, func(q rx.Signal[string], f shardForm) templ.Component {
		return text("<p>" + q.Get() + "</p>")
	})
	for _, on := range []bool{false, true} {
		withTokens(t, on)
		ctx := NewContext(context.Background())
		lead, tail := "", ""
		if on {
			token := render.From(ctx).Token()
			lead, tail = token+" ", " "+token
		}
		got = nil
		html := renderIn(t, ctx, plain.Component(10, "a-b"))
		want := `<!--ts# ` + lead + name + ` 1 ["10","a\u002db"]--><li>a-b 10</li><!--/ts#` + tail + `-->`
		if html != want || !reflect.DeepEqual(got, []any{10, "a-b"}) {
			t.Errorf("tokens %v: rendered\n%s\nwant\n%s\nwith %v", on, html, want, got)
		}
		html = renderIn(t, ctx, withSignal.Component(rx.State(ctx, "query"), shardForm{Name: "n", Tags: []string{"x"}}))
		want = `<!--ts# ` + lead + signalName + ` 2 [[0,"t","query"],{"Name":"n","Tags":["x"]}]--><p>query</p><!--/ts#` + tail + `-->`
		if html != want {
			t.Errorf("tokens %v: rendered\n%s\nwant\n%s", on, html, want)
		}
	}
}

// identityOf returns the page's text of the identity of a signal or derived
// value.
func identityOf(c any) string {
	if id, _, ok := render.SignalOf(c); ok {
		return id.Text()
	}
	id, _, _, _, _ := render.DerivedOf(c)
	return id.Text()
}

// Scopes: identities inside a shard are scoped to its instance, nested
// instances are numbered inside their parent, two instances of one shard
// never share an identity, and identities outside shards go on unchanged.
func TestShardScopes(t *testing.T) {
	var ids []string
	record := func(c any) { ids = append(ids, identityOf(c)) }
	var inner Shard0
	inner = NewShard0(uniqueShardName("inner"), func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			record(rx.State(ctx, "x"))
			return nil
		})
	})
	outer := NewShard1(uniqueShardName("outer"), func(n int) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			record(rx.State(ctx, n))
			record(rx.Derived(ctx, n*2))
			if err := inner.Component().Render(ctx, w); err != nil {
				return err
			}
			record(rx.State(ctx, n))
			return inner.Component().Render(ctx, w)
		})
	})
	ctx := NewContext(context.Background())
	record(rx.State(ctx, 0))
	html := renderIn(t, ctx, templ.Join(outer.Component(1), outer.Component(2)))
	record(rx.State(ctx, 0))
	want := []string{"0", "1:0", "1:1", "1.1:0", "1:2", "1.2:0", "2:0", "2:1", "2.1:0", "2:2", "2.2:0", "1"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("identities %v, want %v", ids, want)
	}
	for _, instance := range []string{" 1 [", " 1.1 [", " 1.2 [", " 2 [", " 2.1 [", " 2.2 ["} {
		if !strings.Contains(html, instance) {
			t.Errorf("no instance %q in %s", instance, html)
		}
	}
}

func TestShardComponentFailures(t *testing.T) {
	ctx := NewContext(context.Background())
	empty := NewShard0(uniqueShardName("nilComponent"), func() templ.Component { return nil })
	if err := empty.Component().Render(ctx, io.Discard); err == nil || !strings.Contains(err.Error(), "no component") {
		t.Errorf("a nil component: error %v", err)
	}

	// A signal of another render carries an identity that means another
	// signal on this page.
	withSignal := NewShard1(uniqueShardName("foreign"), func(q rx.Signal[int]) templ.Component { return text("") })
	foreign := rx.State(NewContext(context.Background()), 1)
	if err := withSignal.Component(foreign).Render(ctx, io.Discard); err == nil || !strings.Contains(err.Error(), "another render") {
		t.Errorf("a signal of another render: error %v", err)
	}

	// Nine levels of shards are one more than a request may name.
	var deep Shard1[int]
	deep = NewShard1(uniqueShardName("deep"), func(n int) templ.Component {
		if n == 0 {
			return text("bottom")
		}
		return deep.Component(n - 1)
	})
	if html := renderIn(t, NewContext(context.Background()), deep.Component(7)); !strings.Contains(html, " 1.1.1.1.1.1.1.1 [") {
		t.Errorf("eight levels: %s", html)
	}
	if err := deep.Component(8).Render(NewContext(context.Background()), io.Discard); err == nil || !strings.Contains(err.Error(), "nest") {
		t.Errorf("nine levels: error %v", err)
	}
}
