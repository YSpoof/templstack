package templgen

import (
	"strings"
	"testing"
)

const rowIndexSource = `package rows

import . "github.com/yspoof/templstack/rx"

templ counter(i int) {
	{{ n := State(ctx, i) }}
	<b>{ n.Get() }</b>
}

templ each(n int) {
	for range n {
		<p>{ children... }</p>
	}
}

templ Rows() {
	{{ count := State(ctx, 2) }}
	<div>
		for i := range count.Get() {
			@counter(i)
		}
	</div>
	<ul>
		for range count.Get() {
			{{ m := State(ctx, 0) }}
			<li>{ m.Get() }</li>
		}
	</ul>
	if count.Get() > 0 {
		@each(count.Get()) {
			{{ k := State(ctx, 0) }}
			<i>{ k.Get() }</i>
		}
	}
}
`

// Rows without a key of a range over an int: a row that declares state, or
// calls a component that does, stops its block (stopRowState), whose loop
// is rendered on the server; a row that renders children holding state
// builds, and its state goes by the row's index ("r" + its ordinal).
func TestRowStateByIndex(t *testing.T) {
	_, files, warnings := generateSource(t, "rows.templ", rowIndexSource)
	var got []string
	for _, w := range warnings {
		got = append(got, w.Error())
	}
	all := strings.Join(got, "\n")
	for _, at := range []string{"rows.templ:19:7", "rows.templ:24:7"} {
		want := at + ": reads state but is rendered once on the server; the browser cannot render it again because its body " + stopRowState + " (at " + at + ")"
		if !strings.Contains(all, want) {
			t.Errorf("no warning %s in\n%s", want, all)
		}
	}
	if len(got) != 2 {
		t.Errorf("warnings %d, want 2:\n%s", len(got), all)
	}
	src := string(files["rows_templ.go"])
	if !strings.Contains(src, `b.enter(\"r\" + String(i1), true);`) || strings.Count(src, "BlockOpen(") != 1 {
		t.Errorf("the children's rows are not kept by index in the one block:\n%s", src[strings.Index(src, "RegisterScript"):])
	}
}
