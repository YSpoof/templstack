package ref_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// shown is a named bool, as a details binding takes.
type shown bool

// openRow is a row with a bool field, for BindAt on a details.
type openRow struct {
	Key  int
	Open bool
}

// renderDetails writes a details element with attrs as the generated code
// does.
func renderDetails(t *testing.T, ctx context.Context, attrs templ.Attributer) string {
	t.Helper()
	var b strings.Builder
	if err := templruntime.RenderAttributes(ctx, &b, &b, "details", attrs); err != nil {
		t.Fatal(err)
	}
	return "<details" + b.String() + ">"
}

// Requirement "Details binding": the server writes open for a true bool,
// none for false, and the marker of the bool form; Bind, BindField and
// BindAt alike.
func TestOpenRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	panel := rx.State(ctx, car{Used: true})
	rows := rx.State(ctx, []openRow{{Key: 1}, {Key: 2, Open: true}})
	for _, c := range []struct {
		name  string
		bound templ.Attributer
		open  bool
	}{
		{"a true signal", ref.BindRef(ctx, rx.State(ctx, true)), true},
		{"a false signal", ref.BindRef(ctx, rx.State(ctx, false)), false},
		{"a named bool", ref.BindRef(ctx, rx.State(ctx, shown(true))), true},
		{"a field of a struct", ref.BindFieldRef(ctx, panel, "Used"), true},
		{"a field of a row", ref.BindAtRef(ctx, rows, 1, "Open"), false},
		{"a field of another row", ref.BindAtRef(ctx, rows, 2, "Open"), true},
	} {
		items := c.bound.Items()
		marker := items[len(items)-1]
		html := renderDetails(t, ctx, ref.OpenRef(c.bound))
		want := `<details data-ts-model="` + templ.EscapeString(marker.Value.(string)) + `">`
		if c.open {
			want = `<details open data-ts-model="` + templ.EscapeString(marker.Value.(string)) + `">`
		}
		if html != want {
			t.Errorf("%s: %s\nwant %s", c.name, html, want)
		}
	}
}

// A binding of a value that is no bool writes no checked: OpenRef refuses
// it at render.
func TestOpenRefRefusesAValue(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, a := range []templ.Attributer{
		ref.BindRef(ctx, rx.State(ctx, "a")),
		ref.BindFieldRef(ctx, rx.State(ctx, car{}), "Model"),
	} {
		if msg := recoverText(func() { ref.OpenRef(a) }); msg != "ref.OpenRef: a binding on <details> takes a bool: its open state" {
			t.Errorf("panic %q", msg)
		}
	}
}
