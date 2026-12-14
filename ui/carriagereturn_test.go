package ui_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// templ writes a carriage return in text and in an attribute value as it is,
// and an HTML parser reads it as a line feed, so a value holding one shows
// changed in server-rendered HTML (docs/templates.md). The component calls
// what templ generates for `<p title={ s }>{ s }</p>`. A templ upgrade that
// escapes the carriage return fails here, and the note goes. What the
// framework writes into an attribute is JSON, whose `\r` is an escape, so a
// signal's value stays exact.
func TestCarriageReturnIsWrittenRaw(t *testing.T) {
	const s = "a\rb\r\nc<&"
	p := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		title, err := templruntime.NewAttributeExpression(s).Resolve(ctx)
		if err != nil {
			return err
		}
		text, err := templ.JoinStringErrs(s)
		if err != nil {
			return err
		}
		_, err = io.WriteString(w, `<p title="`+title+`">`+templ.EscapeString(text)+`</p>`)
		return err
	})
	var buf bytes.Buffer
	if err := p.Render(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}
	const want = "<p title=\"a\rb\r\nc&lt;&amp;\">a\rb\r\nc&lt;&amp;</p>"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	ctx := ui.NewContext(context.Background())
	signal := rx.State(ctx, s)
	got := attrs(t, ref.OnRef(ctx, "click", "0000000a.0", func() { signal.Set("") }, signal))
	if strings.Contains(got, "\r") || !strings.Contains(got, `a\rb\r\nc&lt;&amp;`) {
		t.Errorf("a signal's value in a marker: %q", got)
	}
}
