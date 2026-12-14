// Package migrate holds scripts that rewrite templates when a form of the
// framework changes; this test runs them. It is skipped where python3 is
// not installed: the repository runs no other Python.
package migrate

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// dir holds the files of one run, removed by its exact path.
const dir = "testdata/tmponform"

// run writes files into dir, runs on_form.py on them in the given order
// and returns the files afterwards, with the script's exit error.
func run(t *testing.T, files [][2]string) ([]string, error) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not installed")
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	var paths []string
	for _, f := range files {
		path := filepath.Join(dir, f[0])
		if err := os.WriteFile(path, []byte(f[1]), 0o666); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	out, err := exec.Command(python, append([]string{"-I", "on_form.py"}, paths...)...).CombinedOutput()
	t.Logf("on_form.py: %s", out)
	var after []string
	for _, path := range paths {
		content, rerr := os.ReadFile(path)
		if rerr != nil {
			t.Fatal(rerr)
		}
		after = append(after, string(content))
	}
	return after, err
}

func TestOnForm(t *testing.T) {
	const dotted = `package a

import (
	"example.com/widgets"

	. "github.com/yspoof/templstack/rx"
)

templ A(n Signal[int]) {
	<button onclick={ On(func() { // it's the old form
		n.Set(1) /* don't */
	}) }>a</button>
	<button data-onclick={ On(func() {}) }>kept</button>
	<button { OnClick(func() { n.Set(2) })... } { widgets.OnClick(h)... }>b</button>
	<input { OnEvent("keydown", func(e Event) {})... } { On("app:ready", func() {})... } { On[func()]("dblclick", func() {})... }/>
}
`
	const dottedWant = `package a

import (
	"example.com/widgets"

	"github.com/yspoof/templstack/on"
	. "github.com/yspoof/templstack/rx"
)

templ A(n Signal[int]) {
	<button { on.Click(func() { // it's the old form
		n.Set(1) /* don't */
	})... }>a</button>
	<button data-onclick={ On(func() {}) }>kept</button>
	<button { on.Click(func() { n.Set(2) })... } { widgets.OnClick(h)... }>b</button>
	<input { on.KeyDown(func(e Event) {})... } { on.Event("app:ready", func() {})... } { on.DblClick[func()](func() {})... }/>
}
`
	const aliased = `package a

import r "github.com/yspoof/templstack/rx"

templ B(n r.Signal[int]) {
	<button onclick={ r.On(func() { n.Set(1) }) } { r.OnInput(func() {})... }>a</button>
	<button { OnClick(func() {})... }>not this framework's</button>
}
`
	const aliasedWant = `package a

import "github.com/yspoof/templstack/on"
import r "github.com/yspoof/templstack/rx"

templ B(n r.Signal[int]) {
	<button { on.Click(func() { n.Set(1) })... } { on.Input(func() {})... }>a</button>
	<button { OnClick(func() {})... }>not this framework's</button>
}
`
	got, err := run(t, [][2]string{{"a.templ", dotted}, {"b.templ", aliased}})
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != dottedWant {
		t.Errorf("dot import:\n%s\nwant:\n%s", got[0], dottedWant)
	}
	if got[1] != aliasedWant {
		t.Errorf("alias:\n%s\nwant:\n%s", got[1], aliasedWant)
	}
}

// TestOnFormReports refuses, and writes nothing for, a file that uses on
// as a name of its own, which the import of github.com/yspoof/templstack/on would hide.
func TestOnFormReports(t *testing.T) {
	const named = `package a

import . "github.com/yspoof/templstack/rx"

templ A() {
	{{ on := State(ctx, true) }}
	<button { OnClick(func() { on.Set(false) })... }>a</button>
}
`
	got, err := run(t, [][2]string{{"a.templ", named}})
	if err == nil || got[0] != named {
		t.Errorf("converted a file that uses on as a name (%v):\n%s", err, got[0])
	}
}

// TestOnFormWritesNothingOnError converts a good file and a broken one:
// the script fails and leaves both as they were.
func TestOnFormWritesNothingOnError(t *testing.T) {
	const good = `package a

import . "github.com/yspoof/templstack/rx"

templ A(n Signal[int]) {
	<button onclick={ On(func() { n.Set(1) }) }>a</button>
}
`
	const broken = `package a

import . "github.com/yspoof/templstack/rx"

templ B(n Signal[int]) {
	<button onclick={ On(func() { n.Set(1) ) }>a</button>
}
`
	got, err := run(t, [][2]string{{"a.templ", good}, {"b.templ", broken}})
	if err == nil {
		t.Error("the script succeeded on an unbalanced file")
	}
	if got[0] != good || got[1] != broken {
		t.Errorf("files written after an error:\n%s\n%s", got[0], got[1])
	}
}

// TestOnFormRemovesUnusedImport converts files that used rx only for the
// old handler form: the import of rx goes. A file where a name of rx
// is only a word of the HTML keeps it, with a note.
func TestOnFormRemovesUnusedImport(t *testing.T) {
	const dotted = `package a

import . "github.com/yspoof/templstack/rx"

templ A() {
	<button onclick={ On(func() {}) }>"State" in a string, // State in a comment</button>
}
`
	const dottedWant = `package a

import "github.com/yspoof/templstack/on"

templ A() {
	<button { on.Click(func() {})... }>"State" in a string, // State in a comment</button>
}
`
	const qualified = `package a

import (
	"github.com/yspoof/templstack/rx"
)

templ B() {
	<button { rx.OnClick(func() {})... }>b</button>
}
`
	const qualifiedWant = `package a

import (
	"github.com/yspoof/templstack/on"
)

templ B() {
	<button { on.Click(func() {})... }>b</button>
}
`
	const word = `package a

import . "github.com/yspoof/templstack/rx"

templ C() {
	<button onclick={ On(func() {}) }>Text me</button>
}
`
	const wordWant = `package a

import "github.com/yspoof/templstack/on"
import . "github.com/yspoof/templstack/rx"

templ C() {
	<button { on.Click(func() {})... }>Text me</button>
}
`
	got, err := run(t, [][2]string{{"a.templ", dotted}, {"b.templ", qualified}, {"c.templ", word}})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{dottedWant, qualifiedWant, wordWant} {
		if got[i] != want {
			t.Errorf("file %d:\n%s\nwant:\n%s", i, got[i], want)
		}
	}
}
