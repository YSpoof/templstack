package ref_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// car is the struct of the field bindings' tests.
type car struct {
	Model string
	Year  int
	Price float64
	Used  bool
	Color named
}

// Requirement "Server rendering of a field binding": the field's state
// comes from the struct; the content form writes the marker alone.
func TestBindFieldRendersTheStruct(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	s := rx.State(ctx, car{Model: `Golf "GTI"`, Year: 2020, Price: 1e21, Used: true, Color: "red"})
	for _, c := range []struct {
		field, key string
		value      any
	}{
		{"Model", "value", `Golf "GTI"`},
		{"Year", "value", "2020"},
		{"Price", "value", "1e+21"},
		{"Used", "checked", true},
		{"Color", "value", "red"},
	} {
		items := ref.BindFieldRef(ctx, s, c.field).Items()
		if len(items) != 2 || items[0].Key != c.key || items[0].Value != c.value || items[1].Key != "data-ts-model" {
			t.Errorf("%s: %v, want %s %v and the marker", c.field, items, c.key, c.value)
		}
		if items := ref.BindFieldContentRef(ctx, s, c.field).Items(); len(items) != 1 || items[0].Key != "data-ts-model" {
			t.Errorf("%s, content form: %v", c.field, items)
		}
	}
	if items := ref.BindFieldRef(ctx, rx.State(ctx, car{}), "Used").Items(); items[0].Key != "checked" || items[0].Value != false {
		t.Errorf("a false bool: %v", items)
	}
}

// Requirement "The marker of a field binding": the signal's entry, the
// field's name in a list of one, the options.
func TestBindFieldMarker(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	s := rx.State(ctx, car{Model: "Golf", Year: 2020})
	entry := `[0,"{Model:t,Year:i,Price:f,Used:b,Color:t}",{"Model":"Golf","Year":"2020","Price":"0","Used":false,"Color":""}]`
	for _, c := range []struct {
		a    templ.Attributer
		want string
	}{
		{ref.BindFieldRef(ctx, s, "Model"), `[` + entry + `,["Model"]]`},
		{ref.BindFieldRef(ctx, s, "Model", rx.Lazy), `[` + entry + `,["Model"]] lazy`},
		{ref.BindFieldContentRef(ctx, s, "Year", rx.Debounce(300*time.Millisecond)), `[` + entry + `,["Year"]] debounce:300`},
	} {
		items := c.a.Items()
		last := items[len(items)-1]
		if last.Key != "data-ts-model" || last.Value != render.Marker(ctx, c.want) {
			t.Errorf("got %v\nwant %q", last, c.want)
		}
	}
}

// The panics name BindField and the cause, with BindAt's words.
func TestBindFieldPanics(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	good := rx.State(ctx, car{})
	for _, c := range []struct {
		name string
		f    func()
		want string
	}{
		{"a signal of a scalar", func() { ref.BindFieldRef(ctx, rx.State(ctx, "a"), "Model") }, "must hold a struct, not string"},
		{"a signal of a slice", func() { ref.BindFieldContentRef(ctx, rx.State(ctx, []car{}), "Model") }, "must hold a struct, not []ref_test.car"},
		{"an unknown field", func() { ref.BindFieldRef(ctx, good, "Modle") }, `has no field "Modle"`},
		{"an unexported field", func() { ref.BindFieldRef(ctx, rx.State(ctx, keyless{}), "note") }, `has no field "note"`},
		{"a field name with quotes and a line break", func() { ref.BindFieldRef(ctx, good, "a\"b\nc") }, `has no field "a\"b\nc"`},
		{"an embedded field", func() { ref.BindFieldRef(ctx, rx.State(ctx, exportedEmbedded{}), "Label") }, `has no field "Label"`},
		{"a slice field", func() { ref.BindFieldRef(ctx, rx.State(ctx, oddFields{}), "Tags") }, "holds no string, bool, int or float64"},
		{"a struct field", func() { ref.BindFieldRef(ctx, rx.State(ctx, oddFields{}), "Pair") }, "holds no string, bool, int or float64"},
		{"an int64 field", func() { ref.BindFieldContentRef(ctx, rx.State(ctx, oddFields{}), "Big") }, "holds no string, bool, int or float64"},
		{"an option on a bool field", func() { ref.BindFieldRef(ctx, good, "Used", rx.Lazy) }, "a checkbox or details element writes its signal at once"},
		{"an option on a bool field, content form", func() { ref.BindFieldContentRef(ctx, good, "Used", rx.Lazy) }, "a checkbox or details element writes its signal at once"},
		{"two options", func() { ref.BindFieldRef(ctx, good, "Model", rx.Lazy, rx.Lazy) }, "takes one option"},
		{"a refused delay", func() { ref.BindFieldRef(ctx, good, "Model", rx.Debounce(0)) }, `binding options "debounce:0s" are not lazy or debounce:MS`},
	} {
		if msg := recoverText(c.f); !strings.HasPrefix(msg, "rx.BindField: ") || !strings.Contains(msg, c.want) {
			t.Errorf("%s: panic %q, want one naming BindField and %q", c.name, msg, c.want)
		}
	}
}
