package templgen

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// A component that passes a field of a pointer field on to itself makes a
// path that grows on every pass of a fixed point; beyond maxPathFields the
// generator cannot follow it (pathSource), so the generation ends: a row's
// field (genericbindat.go) is left to the render, a form's path
// (helperpaths.go) stops the view.
func TestRecursivePathEnds(t *testing.T) {
	for name, src := range map[string]string{
		"rowField": `package recurse

import . "github.com/yspoof/templstack/rx"

type Line struct {
	Key  int
	Note string
}

type Col struct {
	Name string
	Next *Col
}

templ Page() {
	{{ lines := State(ctx, []Line{{Key: 1, Note: "a"}}) }}
	@Fields(lines, 1, &Col{Name: "Note"})
}

templ RowField[R any](rows Signal[[]R], key int, field string) {
	<input { BindAt(rows, key, field)... }/>
}

templ Fields[R any](rows Signal[[]R], key int, c *Col) {
	@RowField(rows, key, c.Name)
	if c.Next != nil {
		@Fields(rows, key, c.Next)
	}
}
`,
		"formPath": `package recurse

import "github.com/yspoof/templstack/ui"

type In struct{ Email string }

type Col struct {
	Name string
	Next *Col
}

var form = ui.NewForm("recurse.form", func(cx *ui.Cx, in In) error { return nil })

templ Page() {
	<form { form.Attrs()... }>
		@Fields(form, &Col{Name: "Email"})
	</form>
}

templ Fields[T any](f ui.Form[T], c *Col) {
	<input { f.Field(c.Name)... }/>
	if c.Next != nil {
		@Fields(f, c.Next)
	}
}
`,
	} {
		t.Run(name, func(t *testing.T) {
			dir, err := os.MkdirTemp("testdata", "tmprecurse")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(dir) })
			if err := os.WriteFile(filepath.Join(dir, "recurse.templ"), []byte(src), 0o666); err != nil {
				t.Fatal(err)
			}
			abs, _ := filepath.Abs(dir)
			done := make(chan error, 1)
			go func() {
				_, _, err := New().Package(abs)
				done <- err
			}()
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(testscale.Limit(20 * time.Second)):
				t.Fatal("the generation does not end")
			}
		})
	}
}
