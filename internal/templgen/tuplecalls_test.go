package templgen_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestArgumentsFromOneCall: Go lets one call that returns several values
// supply every argument of another, f(g()). Written so in a template's file,
// a marker is refused at its place, as the generator reads its arguments in
// the call, and so is a declaration of URL state, a snapshot or a storage
// signal, whose key would pass by the rules of a key; a State or a LiveState,
// whose seed the builders read, is refused in a template's body, at every
// level, and generated in a Go function. An If written so is generated, and
// so is any of them in a Go file.
func TestArgumentsFromOneCall(t *testing.T) {
	const head = `package page

import (
	"context"
	"time"

	"github.com/yspoof/templstack/on"
	. "github.com/yspoof/templstack/rx"
)

type Row struct {
	Key  int
	Name string
}

var (
	_ on.Option
	_ time.Duration
	_ context.Context
)

func pair(ctx context.Context) (context.Context, string)           { return ctx, "" }
func triple(ctx context.Context) (context.Context, string, string) { return ctx, "q", "" }
func two() (string, string)                                        { return "title", "x" }
func toggled() (string, string, bool)                              { return "card", "on", true }
func styled() (string, string, string)                             { return "", "width", "1px" }
func watched() (int, func(int))                                    { return 1, func(int) {} }
func leaving() (bool, string)                                      { return true, "leave?" }
func clicked() (func(), on.Option)                                 { return func() {}, on.Option{} }
func ticked() (time.Duration, func())                              { return time.Second, func() {} }
func chosen() (bool, string, string)                               { return true, "a", "b" }
func bound(s Signal[string]) (Signal[string], BindOption)          { return s, Lazy }
func grouped(s Signal[string]) (Signal[string], string)            { return s, "a" }
func rowed(s Signal[[]Row]) (Signal[[]Row], int, string)           { return s, 1, "Name" }
func fielded(s Signal[Row]) (Signal[Row], string)                  { return s, "Name" }

`
	const refused = "takes its arguments written in the call"
	for name, c := range map[string]struct {
		body   string
		marker string // the marker refused, or "" for a call that is none
	}{
		"Derived":          {"{{ d := Derived(pair(ctx)) }}\n\t<p>{ d.Get() }</p>", "Derived"},
		"Attr":             {"<p { Attr(two())... }></p>", "Attr"},
		"Attrs":            {"<p { Attrs(two())... }></p>", "Attrs"},
		"Effect":           {"@Effect(watched())", "Effect"},
		"Class":            {"<p { Class(toggled())... }></p>", "Class"},
		"Style":            {"<p { Style(styled())... }></p>", "Style"},
		"ConfirmLeave":     {"<form { ConfirmLeave(leaving())... }></form>", "ConfirmLeave"},
		"Keep":             {"<p id=\"k\" { Keep(two())... }></p>", "Keep"},
		"Bind":             {"{{ s := State(ctx, \"\") }}\n\t<input { Bind(bound(s))... }/>", "Bind"},
		"BindGroup":        {"{{ s := State(ctx, \"\") }}\n\t<input type=\"radio\" { BindGroup(grouped(s))... }/>", "BindGroup"},
		"BindAt":           {"{{ s := State(ctx, []Row{}) }}\n\t<input { BindAt(rowed(s))... }/>", "BindAt"},
		"BindField":        {"{{ s := State(ctx, Row{}) }}\n\t<input { BindField(fielded(s))... }/>", "BindField"},
		"on.Click":         {"<button { on.Click(clicked())... }></button>", "on.Click"},
		"on.Interval":      {"<p { on.Interval(ticked())... }></p>", "on.Interval"},
		"on.Visible":       {"<p { on.Visible(clicked())... }></p>", "on.Visible"},
		"on.Window":        {"<p { on.Window(on.KeyDown(clicked()))... }></p>", "on.KeyDown"},
		"in a block":       {"{{ s := State(ctx, true) }}\n\tif s.Get() {\n\t\t<p { Attr(two())... }></p>\n\t}", "Attr"},
		"Query":            {"{{ q := Query(triple(ctx)) }}\n\t<p>{ q.Get() }</p>", "Query"},
		"QueryFlag":        {"{{ q := QueryFlag(pair(ctx)) }}\n\tif q.Get() {\n\t\t<p>x</p>\n\t}", "QueryFlag"},
		"Snapshot":         {"{{ q := Snapshot(triple(ctx)) }}\n\t<p>{ q.Get() }</p>", "Snapshot"},
		"LocalStorage":     {"{{ q := LocalStorage(triple(ctx)) }}\n\t<p>{ q.Get() }</p>", "LocalStorage"},
		"Session":          {"{{ q := SessionStorage(triple(ctx)) }}\n\t<p>{ q.Get() }</p>", "SessionStorage"},
		"Memory":           {"{{ q := Memory(triple(ctx)) }}\n\t<p>{ q.Get() }</p>", "Memory"},
		"Broadcast":        {"{{ q := Broadcast(triple(ctx)) }}\n\t<p>{ q.Get() }</p>", "Broadcast"},
		"Leader":           {"{{ q := Leader(pair(ctx)) }}\n\tif q.Get() {\n\t\t<p>x</p>\n\t}", "Leader"},
		"State":            {"{{ q := State(pair(ctx)) }}\n\t<p>{ q.Get() }</p>", "State"},
		"LiveState":        {"{{ q := LiveState(pair(ctx)) }}\n\t<p>{ q.Get() }</p>", "LiveState"},
		"State nested":     {"{{ s := State(ctx, true) }}\n\tif s.Get() {\n\t\t{{ q := State(pair(ctx)) }}\n\t\t<p>{ q.Get() }</p>\n\t}", "State"},
		"LiveState nested": {"{{ s := State(ctx, true) }}\n\tif s.Get() {\n\t\t{{ q := LiveState(pair(ctx)) }}\n\t\t<p>{ q.Get() }</p>\n\t}", "LiveState"},
		"If":               {"{{ s := State(ctx, true) }}\n\tif s.Get() {\n\t\t<p>{ If(chosen()) }</p>\n\t}", ""},
		"seeded":           {"{{ q := Query(ctx, \"q\", \"\") }}\n\t{{ d := Derived(pair(ctx)) }}\n\t{{ s := State(ctx, d.Get()+q.Get()) }}\n\t<p>{ s.Get() }</p>", "Derived"},
	} {
		for _, mark := range []string{"//templstack:page\n", ""} {
			t.Run(fmt.Sprint(name, " page=", mark != ""), func(t *testing.T) {
				defer func() {
					if p := recover(); p != nil {
						t.Errorf("the generator failed: %v", p)
					}
				}()
				src := head + mark + "templ Page() {\n\t" + c.body + "\n}\n"
				_, _, err := generateTemplate(t, src)
				switch {
				case c.marker == "":
					if err != nil {
						t.Errorf("%v", err)
					}
					if v := generator.Verdicts()["github.com/yspoof/templstack/internal/templgen/testdata/tmptemplimport.Page"]; mark != "" && strings.Contains(v.Stop, "a defect") {
						t.Errorf("the builder failed: %s", v.Stop)
					}
				case err == nil || !strings.Contains(err.Error(), c.marker+" "+refused):
					t.Errorf("error %v, want %s %s", err, c.marker, refused)
				}
			})
		}
	}

	// Outside a template: in the Go functions of a template's file, whose
	// markers the rewrite reads and whose keys the rules of a key judge, and
	// in a Go file, whose calls nothing reads by their arguments' places.
	const page = "templ Page() {\n\t{{ s := State(ctx, true) }}\n\tif s.Get() {\n\t\t<p>x</p>\n\t}\n\t{{ _ = made(ctx) }}\n}\n"
	for name, c := range map[string]struct {
		call    string
		marker  string
		inTempl bool // refused in a template's file
	}{
		"State":        {"State(pair(ctx))", "State", false},
		"LiveState":    {"LiveState(pair(ctx))", "LiveState", false},
		"Derived":      {"Derived(pair(ctx))", "Derived", true},
		"Attr":         {"Attr(two())", "Attr", true},
		"Attrs":        {"Attrs(two())", "Attrs", true},
		"Effect":       {"Effect(watched())", "Effect", true},
		"Class":        {"Class(toggled())", "Class", true},
		"Style":        {"Style(styled())", "Style", true},
		"ConfirmLeave": {"ConfirmLeave(leaving())", "ConfirmLeave", true},
		"Keep":         {"Keep(two())", "Keep", true},
		"Bind":         {"Bind(bound(State(ctx, \"\")))", "Bind", true},
		"BindGroup":    {"BindGroup(grouped(State(ctx, \"\")))", "BindGroup", true},
		"BindAt":       {"BindAt(rowed(State(ctx, []Row{})))", "BindAt", true},
		"BindField":    {"BindField(fielded(State(ctx, Row{})))", "BindField", true},
		"on.Click":     {"on.Click(clicked())", "on.Click", true},
		"on.Interval":  {"on.Interval(ticked())", "on.Interval", true},
		"on.Visible":   {"on.Visible(clicked())", "on.Visible", true},
		"on.Window":    {"on.Window(on.KeyDown(clicked()))", "on.KeyDown", true},
		"Query":        {"Query(triple(ctx))", "Query", true},
		"QueryFlag":    {"QueryFlag(pair(ctx))", "QueryFlag", true},
		"Snapshot":     {"Snapshot(triple(ctx))", "Snapshot", true},
		"LocalStorage": {"LocalStorage(triple(ctx))", "LocalStorage", true},
		"Session":      {"SessionStorage(triple(ctx))", "SessionStorage", true},
		"Memory":       {"Memory(triple(ctx))", "Memory", true},
		"Broadcast":    {"Broadcast(triple(ctx))", "Broadcast", true},
		"Leader":       {"Leader(pair(ctx))", "Leader", true},
	} {
		made := "func made(ctx context.Context) any {\n\tv := " + c.call + "\n\treturn v\n}\n"
		for place, sources := range map[string]map[string]string{
			"a Go file":              {"page.templ": "package page\n\n" + dotRx + page, "made.go": head + made},
			"a Go func of the templ": {"page.templ": head + made + "\n" + page},
		} {
			t.Run(name+" in "+place, func(t *testing.T) {
				defer func() {
					if p := recover(); p != nil {
						t.Errorf("the generator failed: %v", p)
					}
				}()
				err := generateFiles(t, sources)
				switch refusal := c.inTempl && len(sources) == 1; {
				case !refusal && err != nil:
					t.Errorf("refused: %v", err)
				case refusal && (err == nil || !strings.Contains(err.Error(), c.marker+" "+refused)):
					t.Errorf("error %v, want %s %s", err, c.marker, refused)
				}
			})
		}
	}
}

// dotRx imports package rx as the templates of the cases do.
const dotRx = "import . \"github.com/yspoof/templstack/rx\"\n\n"

// generateFiles generates a package of sources, by file name, in a
// directory that goes with the test, and returns its error.
func generateFiles(t *testing.T, sources map[string]string) error {
	t.Helper()
	dir, err := os.MkdirTemp("testdata", "tmptuplecalls")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	for name, src := range sources {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	_, _, err = generator.Package(dir)
	return err
}
