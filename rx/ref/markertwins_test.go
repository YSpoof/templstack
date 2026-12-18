package ref_test

import (
	"context"
	"encoding/json/v2"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// The twin table of the markers the builder writes in browser/blockMarkers.js
// (browser/testdata/markertwins.json): BindField, BindAt, their Content and
// Open forms, ConfirmLeave, and on.Leave, on.Flash and on.Failure, as
// templ's generated code writes them. The browser's side is
// browser/test/blockMarkers.twins.test.mjs. UPDATE_GOLDEN=1 writes the
// server's markup into the table.

// person is the struct of the field bindings: {Name:t,Age:i,Score:f,Admin:b}.
type person struct {
	Name  string
	Age   int
	Score float64
	Admin bool
}

// awkward is a text with what an attribute escapes, a letter outside ASCII
// and U+2028, which JavaScript once refused in a string literal.
const awkward = "a\"b<c>&'é "

// in spreads attrs into the element el, as templ's generated code does.
func in(el string, attrs ...templ.Attributer) spread {
	return spread{el, ref.Group(attrs...)}
}

// trigger is on.NAME(handler, options...) of expression key over captures.
func trigger(ctx context.Context, name, key string, options []on.Option, captures ...any) templ.Attributer {
	return ref.TriggerRef(ctx, name, key, 0, options, nil, captures...)
}

// The cases of browser/testdata/markertwins.json, as templ's generated code
// writes them; the refs are those of the JavaScript test's table.
var markerBodies = map[string]templ.ComponentFunc{
	"BindField": func(ctx context.Context, w io.Writer) error {
		p := rx.State(ctx, person{Name: "Ann", Age: 3, Score: 1.5, Admin: true})
		return seq(ctx, w,
			"<input", in("input", ref.BindFieldRef(ctx, p, "Name")), `><input type="number"`, in("input", ref.BindFieldRef(ctx, p, "Age")),
			`><input type="number"`, in("input", ref.BindFieldRef(ctx, p, "Score")), `><input type="checkbox"`, in("input", ref.BindFieldRef(ctx, p, "Admin")), ">")
	},
	"BindFieldForms": func(ctx context.Context, w io.Writer) error {
		p := rx.State(ctx, person{Name: "Ann", Score: 0.25})
		return seq(ctx, w,
			"<input", in("input", ref.BindFieldRef(ctx, p, "Name", rx.Lazy)), `><input type="number"`, in("input", ref.BindFieldRef(ctx, p, "Score", rx.Debounce(300*time.Millisecond))),
			"><textarea", in("textarea", ref.BindFieldContentRef(ctx, p, "Name")), ">"+templ.EscapeString(p.Get().Name)+"</textarea><details", in("details", ref.OpenRef(ref.BindFieldRef(ctx, p, "Admin"))), "></details>")
	},
	"BindFieldAwkward": func(ctx context.Context, w io.Writer) error {
		p := rx.State(ctx, person{Name: awkward, Age: -7, Score: 1e21})
		return seq(ctx, w,
			"<input", in("input", ref.BindFieldRef(ctx, p, "Name")), "><input", in("input", ref.BindFieldRef(ctx, p, "Age")),
			"><input", in("input", ref.BindFieldRef(ctx, p, "Score")), `><input type="checkbox"`, in("input", ref.BindFieldRef(ctx, p, "Admin")), ">")
	},
	"BindAt": func(ctx context.Context, w io.Writer) error {
		list := rx.State(ctx, []intRow{{Key: 1, Note: "x", Qty: 2, Price: 0.5, Done: true}, {Key: 2, Note: "y"}})
		return seq(ctx, w,
			"<input", in("input", ref.BindAtRef(ctx, list, 2, "Note")), `><input type="number"`, in("input", ref.BindAtRef(ctx, list, 9, "Qty")),
			`><input type="checkbox"`, in("input", ref.BindAtRef(ctx, list, 1, "Done")), `><input type="checkbox"`, in("input", ref.BindAtRef(ctx, list, 9, "Done")),
			`><input type="number"`, in("input", ref.BindAtRef(ctx, list, 1, "Price", rx.Debounce(50*time.Millisecond))), "><select", in("select", ref.BindAtContentRef(ctx, list, 2, "Note")), "></select>")
	},
	"BindAtAwkward": func(ctx context.Context, w io.Writer) error {
		list := rx.State(ctx, []strRow{{Key: awkward, Note: awkward}})
		return seq(ctx, w, "<input", in("input", ref.BindAtRef(ctx, list, awkward, "Note")), "><input", in("input", ref.BindAtRef(ctx, list, " ", "Note")), ">")
	},
	"BindAtRows": func(ctx context.Context, w io.Writer) error {
		list := rx.State(ctx, []intRow{{Key: 1, Note: "x"}, {Key: 2, Note: awkward, Done: true}})
		return seq(ctx, w, "<ul>", block("c.4", rows(func(ctx context.Context, w io.Writer) error {
			for _, r := range list.Get() {
				key := strconv.Itoa(r.Key)
				err := seq(ctx, w, `<li data-templstack-key="`+key+`"><input`, in("input", ref.BindAtRef(ctx, list, r.Key, "Note")),
					`><input type="checkbox"`, in("input", ref.BindAtRef(ctx, list, r.Key, "Done")), "></li>")
				if err != nil {
					return err
				}
			}
			return nil
		}), list), "</ul>")
	},
	"BindFieldRows": func(ctx context.Context, w io.Writer) error {
		list := rx.State(ctx, []string{"a", awkward})
		last := rx.State(ctx, "")
		return seq(ctx, w, "<ul>", block("c.5", rows(func(ctx context.Context, w io.Writer) error {
			for _, r := range list.Get() {
				p := rx.State(ctx, person{Name: r})
				err := seq(ctx, w, `<li data-templstack-key="`+templ.EscapeString(r)+`"><input`, in("input", ref.BindFieldRef(ctx, p, "Name")),
					"><form", in("form", ref.ConfirmLeaveRef(ctx, "c.7", p.Get().Admin, "Row "+r, p), trigger(ctx, "leave", "c.1", nil, last)), "></form></li>")
				if err != nil {
					return err
				}
			}
			return nil
		}), list, last), "</ul>")
	},
	"ConfirmLeave": func(ctx context.Context, w io.Writer) error {
		dirty := rx.State(ctx, false)
		return seq(ctx, w, "<form", in("form", ref.ConfirmLeaveRef(ctx, "c.0", dirty.Get(), "Leave? "+awkward, dirty)), "></form>")
	},
	"ConfirmLeaveTwo": func(ctx context.Context, w io.Writer) error {
		a := rx.State(ctx, false)
		b := rx.State(ctx, true)
		return seq(ctx, w, "<form", in("form", ref.ConfirmLeaveRef(ctx, "c.0", a.Get(), "A", a)), in("form", ref.ConfirmLeaveRef(ctx, "c.8", b.Get(), "B", b)), "></form>")
	},
	"Triggers": func(ctx context.Context, w io.Writer) error {
		last := rx.State(ctx, "")
		return seq(ctx, w, "<form",
			in("form", trigger(ctx, "leave", "c.1", nil, last)), in("form", trigger(ctx, "leave", "c.9", []on.Option{on.BeforeFetch}, last)),
			in("form", trigger(ctx, "flash", "c.2", nil, last)), in("form", trigger(ctx, "failure", "c.3", nil, last)), "></form>")
	},
	"Mixed": func(ctx context.Context, w io.Writer) error {
		p := rx.State(ctx, person{Name: "M"})
		dirty := rx.State(ctx, true)
		last := rx.State(ctx, "")
		return seq(ctx, w, "<input",
			in("input", ref.BindFieldRef(ctx, p, "Name")), in("input", ref.ConfirmLeaveRef(ctx, "c.0", dirty.Get(), "M", dirty)), in("input", trigger(ctx, "flash", "c.2", nil, last)), ">")
	},
	"Block": func(ctx context.Context, w io.Writer) error {
		show := rx.State(ctx, true)
		dirty := rx.State(ctx, false)
		p := rx.State(ctx, person{Name: "Ann", Age: 3})
		last := rx.State(ctx, "")
		return seq(ctx, w, "<main>", block("c.6", func(ctx context.Context, w io.Writer) error {
			if !show.Get() {
				return nil
			}
			return seq(ctx, w, "<form",
				in("form", ref.ConfirmLeaveRef(ctx, "c.0", dirty.Get(), "Block "+awkward, dirty), trigger(ctx, "leave", "c.1", nil, last), trigger(ctx, "flash", "c.2", nil, last), trigger(ctx, "failure", "c.3", nil, last)),
				"><input", in("input", ref.BindFieldRef(ctx, p, "Name")), `><input type="number"`, in("input", ref.BindFieldRef(ctx, p, "Age")), "></form>")
		}, show, dirty, p, last), "</main>")
	},
}

// The markers of field bindings, the leave guard and the triggers on.Leave,
// on.Flash and on.Failure render as the builder writes them
// (browser/testdata/markertwins.json).
func TestMarkersTwins(t *testing.T) {
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		writeMarkerTwins(t)
	}
	checkTwins(t, "markertwins.json", markerBodies)
}

// writeMarkerTwins writes the server's markup of each case into the table,
// one case per line.
func writeMarkerTwins(t *testing.T) {
	t.Helper()
	cases := twinCases(t, "markertwins.json")
	lines := make([]string, len(cases))
	for i, c := range cases {
		ctx := ui.NewContext(context.Background())
		region, err := render.EnterRegion(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		if err := markerBodies[c.Name](region, &b); err != nil {
			t.Fatal(err)
		}
		c.Server = strings.ReplaceAll(b.String(), render.From(ctx).Token(), "T")
		line, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		lines[i] = "    " + string(line)
	}
	body := "{\n  \"cases\": [\n" + strings.Join(lines, ",\n") + "\n  ]\n}\n"
	if err := os.WriteFile("../../browser/testdata/markertwins.json", []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
