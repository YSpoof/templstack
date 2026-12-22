package ui

import (
	"encoding/json/v2"
	"slices"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The declarations of the tests of ui.TimeLimit on shards, resources and
// forms.
var (
	limitShard     = NewShard0("uiLimitKindsTest.shard", func() templ.Component { return text("<p>x</p>") }, Every(5*time.Second), TimeLimit(300*time.Millisecond), Debounce(time.Millisecond))
	limitShardNone = NewShard0("uiLimitKindsTest.shardNone", func() templ.Component { return text("<p>x</p>") }, TimeLimit(NoLimit), Live())
	limitResource  = NewResource0("uiLimitKindsTest.resource", func(*Cx) (int, error) { return 0, nil }, Live(), TimeLimit(1500*time.Microsecond), Debounce(300*time.Millisecond))
	limitResNone   = NewResource0("uiLimitKindsTest.resourceNone", func(*Cx) (int, error) { return 0, nil }, TimeLimit(NoLimit))
	limitForm      = NewForm("uiLimitKindsTest.form", func(*Cx, struct{ A string }) error { return nil }, TimeLimit(2*time.Minute))
	limitFormNone  = NewForm("uiLimitKindsTest.formNone", func(*Cx, struct{ A string }) error { return nil }, TimeLimit(NoLimit))
	limitFormPlain = NewForm("uiLimitKindsTest.formPlain", func(*Cx, struct{ A string }) error { return nil })
)

// A shard's limit is its marker word limit=MS, after every and before
// live, limit=0 for NoLimit; none without TimeLimit.
func TestShardTimeLimitWord(t *testing.T) {
	_ = limitShard
	_ = limitShardNone
	for _, c := range []struct {
		name string
		want []string
	}{
		{"uiLimitKindsTest.shard", []string{"debounce=1", "every=5000", "limit=300"}},
		{"uiLimitKindsTest.shardNone", []string{"limit=0"}},
		{"uiOptionsTest.feed", []string{"debounce=200", "every=10000"}},
	} {
		if got := lookupShard(c.name).words; !slices.Equal(got, c.want) {
			t.Errorf("%s: words %q, want %q", c.name, got, c.want)
		}
	}
	if !lookupShard("uiLimitKindsTest.shard").polled {
		t.Error("a shard with Every and TimeLimit is not polled")
	}
}

// A resource's limit is its entry's word limit=MS, after debounce and
// before live, limit=0 for NoLimit; none without TimeLimit.
func TestResourceTimeLimitWord(t *testing.T) {
	for _, c := range []struct {
		entry any
		want  string
	}{
		{limitResource, `[["uiLimitKindsTest.resource","debounce=300","limit=1","live"]]`},
		{limitResNone, `[["uiLimitKindsTest.resourceNone","limit=0"]]`},
	} {
		got, err := render.Payload([]any{c.entry})
		if err != nil || got != c.want {
			t.Errorf("payload %s (%v), want %s", got, err, c.want)
		}
	}
}

// A form's limit is the eighth member of its marker and of its
// descriptor, 0 for NoLimit; a form without TimeLimit writes neither.
func TestFormTimeLimitMember(t *testing.T) {
	_, _, _ = limitForm, limitFormNone, limitFormPlain
	for _, c := range []struct {
		name   string
		marker []any
		wire   []any
	}{
		{"uiLimitKindsTest.form", []any{"uiLimitKindsTest.form", int64(0), "", []string{}, []string{}, []string{}, []string{}, int64(120000)}, []any{"uiLimitKindsTest.form", false, int64(0), []string(nil), []string(nil), []string(nil), []string(nil), int64(120000)}},
		{"uiLimitKindsTest.formNone", []any{"uiLimitKindsTest.formNone", int64(0), "", []string{}, []string{}, []string{}, []string{}, int64(0)}, []any{"uiLimitKindsTest.formNone", false, int64(0), []string(nil), []string(nil), []string(nil), []string(nil), int64(0)}},
		{"uiLimitKindsTest.formPlain", []any{"uiLimitKindsTest.formPlain"}, []any{"uiLimitKindsTest.formPlain", false, int64(0), []string(nil), []string(nil), []string(nil), []string(nil)}},
	} {
		d := render.DescribeForm(c.name)
		if got := d.Marker(""); !equalJSON(t, got, c.marker) {
			t.Errorf("%s: marker %#v, want %#v", c.name, got, c.marker)
		}
		if got := d.Wire(); !equalJSON(t, got, c.wire) {
			t.Errorf("%s: descriptor %#v, want %#v", c.name, got, c.wire)
		}
	}
}

// A limit out of range and a second TimeLimit panic at the declaration of
// a shard, a resource and a form, naming it, as a procedure's.
func TestTimeLimitKindsRefused(t *testing.T) {
	view := func() templ.Component { return text("") }
	read := func(*Cx) (int, error) { return 0, nil }
	submit := func(*Cx, struct{ A string }) error { return nil }
	for _, c := range []struct {
		name  string
		make  func(name string)
		wants []string
	}{
		{"uiLimitKindsTest.shardZero", func(n string) { NewShard0(n, view, TimeLimit(0)) }, []string{`ui: shard "uiLimitKindsTest.shardZero": ui.TimeLimit(0s) is out of range`}},
		{"uiLimitKindsTest.shardTwice", func(n string) { NewShard0(n, view, TimeLimit(time.Second), Every(time.Second), TimeLimit(time.Second)) }, []string{`ui: shard "uiLimitKindsTest.shardTwice" is declared with 2 ui.TimeLimit; give at most one`}},
		{"uiLimitKindsTest.resourceOver", func(n string) { NewResource0(n, read, TimeLimit(maxTimeLimit+time.Millisecond)) }, []string{`ui: resource "uiLimitKindsTest.resourceOver": ui.TimeLimit(`, "is out of range"}},
		{"uiLimitKindsTest.resourceTwice", func(n string) { NewResource0(n, read, TimeLimit(time.Second), TimeLimit(NoLimit)) }, []string{`ui: resource "uiLimitKindsTest.resourceTwice" is declared with 2 ui.TimeLimit`}},
		{"uiLimitKindsTest.formNegative", func(n string) { NewForm(n, submit, TimeLimit(-time.Second)) }, []string{`ui: form "uiLimitKindsTest.formNegative": ui.TimeLimit(-1s) is out of range`}},
		{"uiLimitKindsTest.formTwice", func(n string) { NewForm(n, submit, TimeLimit(time.Second), TimeLimit(time.Second)) }, []string{`ui: form "uiLimitKindsTest.formTwice" is declared with 2 ui.TimeLimit`}},
		{"uiLimitKindsTest.shardNil", func(n string) { NewShard0(n, view, nil) }, []string{`ui: shard "uiLimitKindsTest.shardNil": an option not made by ui.Debounce, ui.Every, ui.Live or ui.TimeLimit`}},
	} {
		mustPanic(t, c.name, func() { c.make(c.name) }, c.wants...)
		if lookupShard(c.name) != nil || lookupEntry(c.name) != nil || lookupForm(c.name) != nil {
			t.Errorf("%s: registered despite the panic", c.name)
		}
	}
}

// Debounce, Every and Live are options of shards and resources only: a
// procedure and a form refuse them at compile time.
func TestShardOptionsNotOfProceduresOrForms(t *testing.T) {
	for _, o := range []any{Debounce(time.Millisecond), Every(time.Second), Live()} {
		if _, ok := o.(ProcOption); ok {
			t.Errorf("%#v is a ProcOption", o)
		}
		if _, ok := o.(FormOption); ok {
			t.Errorf("%#v is a FormOption", o)
		}
		if _, ok := o.(ResourceOption); !ok {
			t.Errorf("%#v is not a ResourceOption", o)
		}
	}
	// A stream takes none of them, TimeLimit included (docs/timelimits.md).
	for _, o := range []any{Debounce(time.Millisecond), Every(time.Second), Live(), TimeLimit(time.Second)} {
		if is[StreamOption](o) {
			t.Errorf("%#v is a StreamOption", o)
		}
	}
	var o any = TimeLimit(time.Second)
	for _, ok := range []bool{is[ProcOption](o), is[FormOption](o), is[ResourceOption](o), is[ShardOption](o)} {
		if !ok {
			t.Errorf("TimeLimit is not an option of every kind")
		}
	}
}

func is[T any](v any) bool { _, ok := v.(T); return ok }

// equalJSON reports whether got and want write the same JSON.
func equalJSON(t *testing.T, got, want any) bool {
	t.Helper()
	g, err1 := json.Marshal(got, json.FormatNilSliceAsNull(true))
	w, err2 := json.Marshal(want, json.FormatNilSliceAsNull(true))
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	return string(g) == string(w)
}
