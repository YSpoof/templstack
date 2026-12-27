package templgen_test

import (
	"slices"
	"strings"
	"testing"
)

// Rule: the generator refuses, at the call and in the server's words, the
// options of Bind, BindAt or BindField that the server refuses at render
// whatever their values: more than one, one for a bool, a Debounce of a
// constant that is no delay. Any other option is left to the server: a
// variable, a function's result, a slice.
func TestBindingOptionsRefused(t *testing.T) {
	const src = `package page

import (
	"time"

	. "github.com/yspoof/templstack/rx"
)

type row struct {
	Key  int
	Name string
	Done bool
}

func pick() BindOption { return Lazy }

templ Page(own BindOption, all []BindOption, wait time.Duration, field string) {
	{{ s := State(ctx, "") }}
	{{ on := State(ctx, false) }}
	{{ f := State(ctx, row{}) }}
	{{ rows := State(ctx, []row{}) }}
	<input { Bind(s)... }/>
	<input { Bind(on)... }/>
	<input { BindField(f, "Name")... }/>
	<input { BindAt(rows, 1, "Name")... }/>
	<input { CALL... }/>
}
`
	const one = ": a binding takes one option, Lazy or Debounce"
	const atOnce = ": a checkbox or details element writes its signal at once; Lazy and Debounce apply to text and number fields"
	for call, want := range map[string]string{
		"Bind(s, Lazy, Lazy)":                       "rx.Bind" + one,
		"Bind(s, Lazy, Debounce(time.Second))":      "rx.Bind" + one,
		"Bind(s, own, pick())":                      "rx.Bind" + one,
		`BindField(f, "Name", Lazy, own)`:           "rx.BindField" + one,
		`BindField(f, field, Lazy, own)`:            "rx.BindField" + one,
		`BindAt(rows, 1, "Name", Lazy, Lazy)`:       "rx.BindAt" + one,
		"Bind(on, Lazy)":                            "rx.Bind" + atOnce,
		"Bind(on, own)":                             "rx.Bind" + atOnce,
		`BindField(f, "Done", Lazy, Lazy)`:          "rx.BindField" + atOnce,
		`BindAt(rows, 1, "Done", Lazy)`:             "rx.BindAt" + atOnce,
		"Bind(s, Debounce(2*time.Hour))":            `rx.Bind: binding options "debounce:2h0m0s" are not lazy or debounce:MS`,
		"Bind(s, BindOption{})":                     `rx.Bind: binding options "" are not lazy or debounce:MS`,
		"Bind(s, Lazy)":                             "",
		"Bind(s, own)":                              "",
		"Bind(s, pick())":                           "",
		"Bind(s, Debounce(wait))":                   "",
		"Bind(s, all...)":                           "",
		`BindField(f, field, own)`:                  "",
		`BindAt(rows, 1, "Name", Debounce(50*1e6))`: "",
		`BindGroup(s, "a")`:                         "",
	} {
		t.Run(call, func(t *testing.T) {
			generated, _, err := generateTemplate(t, strings.Replace(src, "CALL", call, 1))
			switch {
			case want == "" && err != nil:
				t.Errorf("refused: %v", err)
			case want == "" && strings.Contains(call, "all...") && !strings.Contains(generated, "BindRef(ctx, s, all...)"):
				t.Errorf("the slice is not passed on:\n%s", strings.Join(slices.Collect(strings.Lines(generated)), ""))
			case want != "" && (err == nil || !strings.HasSuffix(err.Error(), "page.templ:26:11: "+want)):
				t.Errorf("got %v, want an error at the call: %s", err, want)
			}
		})
	}
}
