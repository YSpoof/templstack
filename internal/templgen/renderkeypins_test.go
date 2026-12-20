package templgen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPathCutOff follows a form field's path through a component that
// passes a field of a pointer field on to itself (maxPathFields,
// helperpaths.go pathSource): a path of eight fields is followed, so a name
// that is no field of the input at its end is reported at generation; one of
// nine fields is not, and its name is left to the render.
func TestPathCutOff(t *testing.T) {
	for _, fields := range []int{1, maxPathFields, maxPathFields + 1} {
		t.Run(fmt.Sprintf("%dFields", fields), func(t *testing.T) {
			// The literal that gives the bad name is reached by fields-1
			// selections of Next and one of Name.
			lit := `&Col{Name: "Nope"}`
			for i := 1; i < fields; i++ {
				lit = `&Col{Name: "Email", Next: ` + lit + `}`
			}
			src := `package cutoff

import "github.com/yspoof/templstack/ui"

type In struct{ Email string }

type Col struct {
	Name string
	Next *Col
}

var form = ui.NewForm("cutoff.form", func(cx *ui.Cx, in In) error { return nil })

templ Page() {
	<form { form.Attrs()... }>
		@Fields(form, ` + lit + `)
	</form>
}

templ Fields[T any](f ui.Form[T], c *Col) {
	<input { f.Field(c.Name)... }/>
	if c.Next != nil {
		@Fields(f, c.Next)
	}
}
`
			dir, err := os.MkdirTemp("testdata", "cutoff")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(dir) })
			if err := os.WriteFile(filepath.Join(dir, "cutoff.templ"), []byte(src), 0o666); err != nil {
				t.Fatal(err)
			}
			abs, _ := filepath.Abs(dir)
			_, _, err = New().Package(abs)
			reported := err != nil && strings.Contains(err.Error(), `In has no field "Nope"`)
			switch {
			case err != nil && !reported:
				t.Fatal(err)
			case fields <= maxPathFields && !reported:
				t.Errorf("a path of %d fields is followed, its wrong name is not reported", fields)
			case fields > maxPathFields && reported:
				t.Errorf("a path of %d fields is reported at generation, beyond the %d the generator follows", fields, maxPathFields)
			}
		})
	}
}

// TestRenderKeyOncePerRequest: a function ui.OncePerRequest runs during the
// render, so a key it reads in a statement is a render key
// (testdata/renderkeys/once.templ; the warning for a field bound to a key
// given to a component the generator does not read is in renderkeys.golden).
func TestRenderKeyOncePerRequest(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/renderkeys/kit", "testdata/renderkeys")
	src := string(files["once_templ.go"])
	for _, key := range []string{"once", "tq"} {
		if !strings.Contains(src, `templstackref.RenderKey(Query(ctx, "`+key+`"`) {
			t.Errorf("%s is not a render key on the server", key)
		}
	}
}
