package templgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rowListsSource holds lists of rows: element rows, component rows, rows
// after a declaration, inline rows with nothing after their loop; and loops
// that are not: nested loops, rows of two nodes, inline rows that templ
// follows with a space (text or an inline element after the loop), and a
// loop in a component.
const rowListsSource = `package rows

import (
	. "github.com/yspoof/templstack/rx"
)

templ Lists(xs []string) {
	{{ list := State(ctx, xs) }}
	if len(list.Get()) >= 0 {
		<ul>
			for _, x := range list.Get() {
				<li>{ x }</li>
			}
		</ul>
		<ol>
			for _, x := range list.Get() {
				for _, y := range list.Get() {
					<li>{ x }{ y }</li>
				}
			}
		</ol>
		<p>
			for _, x := range list.Get() {
				<b>{ x }</b> <i>{ x }</i>
			}
			for _, x := range list.Get() {
				<span>{ x }</span>
			}
			text
		</p>
		<div>
			for _, x := range list.Get() {
				@item(x)
			}
			@items(list.Get())
		</div>
		<menu>
			for _, x := range list.Get() {
				{{ id := "k" + x }}
				<li data-templstack-key={ id }>{ x }</li>
			}
		</menu>
		<nav>
			for _, x := range list.Get() {
				<a href="/">{ x }</a>
			}
		</nav>
		<nav>
			for _, x := range list.Get() {
				<button id={ x }>{ x }</button>
			}
			<span>after</span>
		</nav>
	}
}

templ item(x string) {
	<em>{ x }</em>
}

templ items(xs []string) {
	for _, x := range xs {
		<u>{ x }</u>
	}
}
`

// A loop is a list of rows only in the block's own body, not nested in
// another loop, with one element (or one component call of one element) per
// row and no space after each: the function marks only those, and the
// server writes RowsOpen and RowsClose around only those.
func TestRowLists(t *testing.T) {
	dir, err := os.MkdirTemp("testdata", "blockrows")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, "rows.templ"), []byte(rowListsSource), 0o666); err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(dir)
	files, warnings, err := New().Package(abs)
	if err != nil || len(warnings) > 0 {
		t.Fatalf("%v %v", err, warnings)
	}
	src := string(files["rows_templ.go"])
	for _, want := range []struct {
		text string
		n    int
	}{
		{"b.list()", 4},
		{"b.listEnd()", 4},
		{"b.row(o.length, String(i2))", 3},
		{"b.rowEnd(o.length)", 4},
		{"templstackref.RowsOpen(ctx, templ_7745c5c3_Buffer)", 4},
		{"templstackref.RowsClose(ctx, templ_7745c5c3_Buffer)", 4},
	} {
		if n := strings.Count(src, want.text); n != want.n {
			t.Errorf("%d of %s, want %d", n, want.text, want.n)
		}
	}
	// A row after a declaration is keyed by its element's key.
	if !strings.Contains(src, `b.row(o.length, ((id) => id)(v_id))`) {
		t.Errorf("the row after a declaration is not keyed by its element:\n%s", src[strings.Index(src, "RegisterScript"):])
	}
	// The list's rows are an <li> and the component's <em>, unkeyed.
	table := src[strings.Index(src, "RegisterScript"):]
	for _, row := range []string{`b.row(o.length, String(i2));\n      o += \"<li>\"`, `b.row(o.length, String(i2));\n      o += b.component(`} {
		if !strings.Contains(table, row) {
			t.Errorf("no row %s in\n%s", row, table)
		}
	}
}

// rowKeyAfterStateSource holds rows whose key reads a variable declared
// after the row's State: with :=, the key would be read before the variable
// is declared, so the row is refused as a row without a key; with var, the
// block stops earlier, at the statement (a block's {{ }} declares with :=
// only), so no key reaches the function.
const rowKeyAfterStateSource = `package rows

import (
	. "github.com/yspoof/templstack/rx"
)

templ Later(xs []string) {
	{{ list := State(ctx, xs) }}
	<ul>
		for _, x := range list.Get() {
			{{ n := State(ctx, 0) }}
			{{ id := "k" + x }}
			<li data-templstack-key={ id }>{ n.Get() }</li>
		}
	</ul>
	<ol>
		for _, x := range list.Get() {
			{{ n := State(ctx, 0) }}
			{{ var id = "k" + x }}
			<li data-templstack-key={ id }>{ n.Get() }</li>
		}
	</ol>
}
`

func TestRowKeyAfterState(t *testing.T) {
	dir, err := os.MkdirTemp("testdata", "blockrows")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, "rows.templ"), []byte(rowKeyAfterStateSource), 0o666); err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(dir)
	files, warnings, err := New().Package(abs)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range warnings {
		got = append(got, w.Error())
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{
		"rows.templ:10:7: reads state but is rendered once on the server; the browser cannot render it again because its body " + stopRowState + " (at rows.templ:10:7)",
		"rows.templ:17:7: reads state but is rendered once on the server; the browser cannot render it again because its body " + stopStatement + " (at rows.templ:19:7)",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no warning %s in\n%s", want, all)
		}
	}
	if src := string(files["rows_templ.go"]); strings.Contains(src, "b.row(") {
		t.Errorf("a row keyed before its key's variable is declared:\n%s", src[strings.Index(src, "RegisterScript"):])
	}
}
