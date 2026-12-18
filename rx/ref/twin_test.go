package ref_test

import (
	"context"
	"encoding/json/v2"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// The twin tables of templates (browser/testdata/components.json): each
// case holds a template's source and the markup the server writes for it in
// a page region, with the render's token written T. The server's side is
// written here by hand as templ's generated code writes it; the browser's,
// the JavaScript the generator emits, by hand too
// (browser/test/blockRender.components.test.mjs), and its render is held to
// the same markup and identities.

// twinCase is a case of a twin table of templates.
type twinCase struct {
	Name   string `json:"name"`
	Templ  string `json:"templ"`
	Server string `json:"server"`
}

// twinCases reads the cases of the twin table file under browser/testdata.
func twinCases(t *testing.T, file string) []twinCase {
	t.Helper()
	data, err := os.ReadFile("../../browser/testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Cases []twinCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	return table.Cases
}

// checkTwins renders each case of file with the body of its name in a page
// region and compares the markup with the case's, byte for byte; a case
// without a body, or a body without a case, fails.
func checkTwins(t *testing.T, file string, bodies map[string]templ.ComponentFunc) {
	t.Helper()
	cases := twinCases(t, file)
	var names []string
	for _, c := range cases {
		names = append(names, c.Name)
		body, ok := bodies[c.Name]
		if !ok {
			t.Errorf("%s: no server body", c.Name)
			continue
		}
		ctx := ui.NewContext(context.Background())
		token := render.From(ctx).Token()
		region, err := render.EnterRegion(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		if err := body(region, &b); err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		if got := strings.ReplaceAll(b.String(), token, "T"); got != c.Server {
			t.Errorf("%s:\ngot  %s\nwant %s", c.Name, got, c.Server)
		}
	}
	for name := range bodies {
		if !slices.Contains(names, name) {
			t.Errorf("%s: a server body without a case", name)
		}
	}
}

// spread is an attribute list spread on an element: { attrs... }.
type spread struct {
	element string
	attrs   templ.Attributer
}

// seq writes parts in order, as templ's generated code does: a string as it
// is, a component rendered, a spread as RenderAttributes writes it.
// State calls are statements before it: its arguments are evaluated first.
func seq(ctx context.Context, w io.Writer, parts ...any) error {
	for _, p := range parts {
		var err error
		switch p := p.(type) {
		case string:
			_, err = io.WriteString(w, p)
		case templ.Component:
			err = p.Render(ctx, w)
		case spread:
			err = templruntime.RenderAttributes(ctx, w, w, p.element, p.attrs)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// block writes the block of the expression key with captures around body,
// as generated code does.
func block(key string, body templ.ComponentFunc, captures ...any) templ.ComponentFunc {
	return func(ctx context.Context, w io.Writer) error {
		if err := ref.BlockOpen(ctx, w, key, captures...); err != nil {
			return err
		}
		if err := body(ctx, w); err != nil {
			return err
		}
		return ref.BlockClose(ctx, w)
	}
}

// rows writes a block's list of rows around body, as generated code does.
func rows(body templ.ComponentFunc) templ.ComponentFunc {
	return func(ctx context.Context, w io.Writer) error {
		if err := ref.RowsOpen(ctx, w); err != nil {
			return err
		}
		if err := body(ctx, w); err != nil {
			return err
		}
		return ref.RowsClose(ctx, w)
	}
}

// withChildren renders c with children, as templ's generated code calls a
// component with a children block.
func withChildren(c templ.Component, children templ.ComponentFunc) templ.ComponentFunc {
	return func(ctx context.Context, w io.Writer) error {
		return c.Render(templ.WithChildren(ctx, children), w)
	}
}

// callee is a templ component that writes children: body gets the children
// the caller passed, and a context without them, as templ's generated code
// starts a component.
func callee(body func(ctx context.Context, w io.Writer, children templ.Component) error) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		children := templ.GetChildren(ctx)
		return body(templ.ClearChildren(ctx), w, children)
	})
}
