package rx_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"math"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// Named types, to check that values are read by kind. celsius is declared in
// text_test.go.
type flag bool
type name string

// The rendering helpers return the output with the render's token replaced
// by rendertest.Placeholder; lead and tail give the placeholder where the
// form that render.MarkerTokens selects has it, so the tests follow it.

// attrs renders a as templ renders spread attributes on a p element.
func attrs(t *testing.T, a templ.Attributer) string {
	t.Helper()
	return attrsIn(t, context.Background(), a)
}

// attrsIn renders a as templ renders spread attributes on a p element,
// with ctx.
func attrsIn(t *testing.T, ctx context.Context, a templ.Attributer) string {
	t.Helper()
	var buf bytes.Buffer
	if err := templruntime.RenderAttributes(ctx, &buf, &buf, "p", a); err != nil {
		t.Fatalf("RenderAttributes: %v", err)
	}
	return rendertest.MaskTokens(buf.String())
}

// render renders c outside HTTP with ctx, or a new render context when ctx
// is nil, and fails the test on an error.
func render(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	if ctx == nil {
		ctx = ui.NewContext(context.Background())
	}
	var buf bytes.Buffer
	if err := c.Render(ctx, &buf); err != nil {
		t.Fatalf("Render: %v", err)
	}
	return rendertest.MaskTokens(buf.String())
}

// lead is the placeholder and a space where a marker's fields start with
// the token; tail a space and the placeholder at the end of an end comment.
func lead() string {
	if internalrender.MarkerTokens {
		return rendertest.Placeholder + " "
	}
	return ""
}

func tail() string {
	if internalrender.MarkerTokens {
		return " " + rendertest.Placeholder
	}
	return ""
}

// marker is the value of a marker attribute with fields.
func marker(_ context.Context, fields string) string { return lead() + fields }

// textMarker is a reactive text showing text.
func textMarker(ref, payload, text string) string {
	return "<!--ts$ " + lead() + ref + " " + payload + "-->" + text + "<!--/ts$" + tail() + "-->"
}

// mustPanic runs f and returns its panic message, failing the test when f
// does not panic.
func mustPanic(t *testing.T, f func()) (message string) {
	t.Helper()
	defer func() {
		switch p := recover().(type) {
		case nil:
			t.Error("no panic")
		case error:
			message = p.Error()
		case string:
			message = p
		}
	}()
	f()
	return ""
}

func TestTextRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	count := rx.State(ctx, 3)
	// Scenario "Initial value without JavaScript": the text is plain HTML.
	if got, want := render(t, ctx, ref.TextRef("0000000a.1", count.Get(), count)), textMarker("0000000a.1", `[[0,"i","3"]]`, "3"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := render(t, nil, ref.TextRef("0000000a.1", "<b>&", "x")), textMarker("0000000a.1", `["x"]`, "&lt;b&gt;&amp;"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStaticText(t *testing.T) {
	for v, want := range map[any]string{2.5: "2.5", 1e21: "1e+21", "<a>&": "&lt;a&gt;&amp;", true: "true"} {
		var got string
		switch v := v.(type) {
		case float64:
			got = render(t, nil, ref.StaticText(v))
		case string:
			got = render(t, nil, ref.StaticText(v))
		case bool:
			got = render(t, nil, ref.StaticText(v))
		}
		if got != want {
			t.Errorf("StaticText(%v) = %q, want %q", v, got, want)
		}
	}
}

// TestCaptures pins the payload entry of each capture type.
func TestCaptures(t *testing.T) {
	tenth := 0.1 // a variable, so 0.1 + 0.2 is not computed exactly at compile time
	tests := []struct {
		name     string
		captures func(ctx context.Context) []any
		want     string
	}{
		{"none", func(context.Context) []any { return nil }, `[]`},
		{"int", func(context.Context) []any { return []any{-3, math.MaxInt64} },
			`["\u002d3","9223372036854775807"]`},
		{"float", func(context.Context) []any {
			return []any{1.5, tenth + 0.2, 1e21, 1e-7, math.NaN(), math.Inf(1), math.Inf(-1), math.Copysign(0, -1), 0.0, celsius(-2.5)}
		}, `["1.5","0.30000000000000004","1e+21","1e\u002d7","NaN","Infinity","\u002dInfinity","\u002d0","0","\u002d2.5"]`},
		// Structs and slices travel as typed values; the expression table
		// gives their types.
		{"composite", func(context.Context) []any {
			return []any{[]string{"a"}, struct {
				N int
				T []bool
			}{2, nil}}
		}, `[["a"],{"N":"2","T":[]}]`},
		{"string", func(context.Context) []any { return []any{"a-b", name("<&>"), ""} },
			`["a\u002db","\u003c\u0026\u003e",""]`},
		{"bool", func(context.Context) []any { return []any{true, flag(false)} }, `[true,false]`},
		{"signals", func(ctx context.Context) []any {
			return []any{rx.State(ctx, 7), rx.State(ctx, math.NaN()), rx.State(ctx, "s"), rx.State(ctx, false), rx.State(ctx, celsius(1)),
				rx.State(ctx, []struct{ X float64 }{{0.5}})}
		}, `[[0,"i","7"],[1,"f","NaN"],[2,"t","s"],[3,"b",false],[4,"f","1"],[5,"[{X:f}]",[{"X":"0.5"}]]]`},
	}
	for _, test := range tests {
		ctx := ui.NewContext(context.Background())
		got := render(t, ctx, ref.TextRef("0000000a.1", "", test.captures(ctx)...))
		if want := textMarker("0000000a.1", test.want, ""); got != want {
			t.Errorf("%s: got %s, want %s", test.name, got, want)
		}
	}
}

func TestAttrRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	open := rx.State(ctx, true)
	m := func(fields string) string { return marker(ctx, fields) }
	tests := []struct {
		attrs templ.Attributer
		want  string
	}{
		{ref.AttrRef(ctx, "hidden", "0000000a.2", open.Get(), open), ` hidden data-ts-0000000a.2="` + m(`b hidden [[0,&#34;b&#34;,true]]`) + `"`},
		{ref.AttrRef(ctx, "hidden", "0000000a.2", flag(false), open), ` data-ts-0000000a.2="` + m(`b hidden [[0,&#34;b&#34;,true]]`) + `"`},
		{ref.AttrRef(ctx, "href", "0000000a.3", "javascript:x", "javascript:x", 2.5, -1),
			` href="#" data-ts-0000000a.3="` + m(`b href [&#34;javascript:x&#34;,&#34;2.5&#34;,&#34;-1&#34;]`) + `"`},
		// The binding is named by reference, so a name containing src needs
		// no URL treatment, and the case of an SVG name survives.
		{ref.AttrRef(ctx, "viewBox", "0000000a.4", "0 0 10 10", open), ` viewBox="0 0 10 10" data-ts-0000000a.4="` + m(`b viewBox [[0,&#34;b&#34;,true]]`) + `"`},
		{ref.AttrRef(ctx, "src", "0000000a.5", "/a.png", "http://x/a.png"), ` src="/a.png" data-ts-0000000a.5="` + m(`b src [&#34;http://x/a.png&#34;]`) + `"`},
	}
	for _, test := range tests {
		if got := attrsIn(t, ctx, test.attrs); got != test.want {
			t.Errorf("got  %s\nwant %s", got, test.want)
		}
	}
}

func TestStaticAttr(t *testing.T) {
	tests := []struct {
		attrs templ.Attributer
		want  string
	}{
		{ref.StaticAttr("hidden", true), ` hidden`},
		{ref.StaticAttr("hidden", false), ``},
		{ref.StaticAttr("hidden", flag(true)), ` hidden`},
		{ref.StaticAttr("tabindex", -3), ` tabindex="-3"`},
		{ref.StaticAttr("width", 200), ` width="200"`},
		{ref.StaticAttr("data-t", celsius(1.5)), ` data-t="1.5"`},
		{ref.StaticAttr("data-t", 1e21), ` data-t="1e+21"`},
		{ref.StaticAttr("title", name("a&b")), ` title="a&amp;b"`},
		{ref.StaticAttr("title", `<"x">`), ` title="&lt;&#34;x&#34;&gt;"`},
		// Scenario "Attribute breakout": one title attribute, no onmouseover.
		{ref.StaticAttr("title", `" onmouseover="x`), ` title="&#34; onmouseover=&#34;x"`},
		{ref.StaticAttr("title", "javascript:alert(1)"), ` title="javascript:alert(1)"`},
	}
	for _, test := range tests {
		if got := attrs(t, test.attrs); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

// templFailed is what templ writes for a URL it refuses.
const templFailed = "about:invalid#TemplFailedSanitizationURL"

// TestURLNeutralizing checks ui's rule, which the browser also applies, and
// templ's own sanitizing after it: a value either rule refuses is not
// written.
func TestURLNeutralizing(t *testing.T) {
	tests := []struct {
		attr, url, want string
	}{
		// Scenario "Script URL".
		{"href", "javascript:alert(1)", `#`},
		{"href", "JaVaScRiPt:alert(1)", `#`},
		{"href", "   javascript:alert(1)", `#`},
		{"href", "\x01\x1f javascript:alert(1)", `#`},
		{"href", "java\tscript:alert(1)", `#`},
		{"href", "java\nscript:alert(1)", `#`},
		{"href", "javascript\t:alert(1)", `#`},
		{"href", "vbscript:msgbox(1)", `#`},
		{"href", "data:text/html,<script>alert(1)</script>", `#`},
		{"href", "ftp://host/file", `#`},
		{"HREF", "javascript:alert(1)", `#`},
		{"SrC", "javascript:alert(1)", `#`},
		{"src", "data:image/png;base64,AAAA", `#`},
		{"action", "javascript:x", `#`},
		{"formaction", "javascript:x", `#`},
		{"poster", "javascript:x", `#`},
		{"ping", "javascript:x", `#`},
		{"cite", "javascript:x", `#`},
		{"data", "javascript:x", `#`},
		{"xlink:href", "javascript:x", `#`},
		{"xlink:href", "/posts/1", `/posts/1`},
		// Every attribute templ treats as one URL, by its classification.
		{"data-src", "javascript:x", `#`},
		{"background", "javascript:x", `#`},
		{"codebase", "javascript:x", `#`},
		{"manifest", "javascript:x", `#`},
		{"xmlns:x", "javascript:x", `#`},
		{"iconurl", "javascript:x", `#`},
		{"Data-Src", "/a.png", `/a.png`},
		// Scenario "Relative URL".
		{"href", "/posts/1", `/posts/1`},
		{"href", "posts/1", `posts/1`},
		{"href", "//host/path", `//host/path`},
		{"href", "?q=1", `?q=1`},
		{"href", "#frag", `#frag`},
		{"href", "", ``},
		{"href", "a/b:c", `a/b:c`},
		{"href", "javascript&#58;alert(1)", `javascript&amp;#58;alert(1)`},
		{"href", "http://example.com/", `http://example.com/`},
		{"href", "HTTPS://example.com/a?b=1&c=2", `HTTPS://example.com/a?b=1&amp;c=2`},
		{"href", "mailto:a@example.com", `mailto:a@example.com`},
		{"href", "tel:+1-555", `tel:+1-555`},
		// ui reads these as relative or as http, templ refuses them.
		{"href", "1http:x", templFailed},
		{"href", ":x", templFailed},
		{"href", "  https://example.com/", templFailed},
	}
	for _, test := range tests {
		got := attrs(t, ref.StaticAttr(test.attr, test.url))
		if want := ` ` + test.attr + `="` + test.want + `"`; got != want {
			t.Errorf("StaticAttr(%q, %q) = %q, want %q", test.attr, test.url, got, want)
		}
	}
}

func TestOnRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	count := rx.State(ctx, 3)
	got := attrsIn(t, ctx, ref.OnRef(ctx, "click", "0000000a.0", func() { count.Set(count.Get() + 1) }, count, 5, "a-b"))
	if want := ` data-ts-0000000a.0="` + marker(ctx, `e click [[0,&#34;i&#34;,&#34;3&#34;],&#34;5&#34;,&#34;a-b&#34;]`) + `"`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	got = attrsIn(t, ctx, ref.OnRef(ctx, "input", "0000000a.1", func(e rx.Event) { _ = e.Value() }))
	if want := ` data-ts-0000000a.1="` + marker(ctx, `e input []`) + `"`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestGroup(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	text := rx.State(ctx, "hi")
	m := func(fields string) string { return marker(ctx, fields) }
	got := attrsIn(t, ctx, ref.Group(ref.StaticAttr("title", "z"), ref.AttrRef(ctx, "aria-busy", "0000000a.2", "a", text), ref.StaticAttr("alt", "y")))
	want := ` title="z" aria-busy="a" data-ts-0000000a.2="` + m(`b aria-busy [[0,&#34;t&#34;,&#34;hi&#34;]]`) + `" alt="y"`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// Scenario "Two signals": signals of one render carry distinct identities.
func TestSignalIdentitiesInPage(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	a, b := rx.State(ctx, 1), rx.State(ctx, 1)
	got := render(t, ctx, templ.Join(ref.TextRef("0000000a.0", 1, a), ref.TextRef("0000000a.1", 1, b)))
	if want := textMarker("0000000a.0", `[[0,"i","1"]]`, "1") + textMarker("0000000a.1", `[[1,"i","1"]]`, "1"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRefusedAttributeNames(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, name := range []string{"srcdoc", "SrcDoc", "class", "Class", "style", "to", "from", "values", "BY", "onclick", "ONCLICK", "hx-on:click", "HX-ON::after-request",
		"data-hx-on:click", "Data-Hx-On-Click", "data-ts-x", "data-TS-0000000a.1", "a b", "", `a"`, "a=b"} {
		if message := mustPanic(t, func() { ref.StaticAttr(name, "x") }); !strings.Contains(message, "rx.Attr") {
			t.Errorf("%q: panic %q does not name rx.Attr", name, message)
		}
		mustPanic(t, func() { ref.AttrRef(ctx, name, "0000000a.0", "x") })
	}
}

func TestInvalidEventAndReference(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	mustPanic(t, func() { ref.OnRef(ctx, "cli ck", "0000000a.0", func() {}) })
	for _, bad := range []string{"", "k.0", "0000000A.0", "0000000a", "0000000a.", "0000000a.x", "0000000a.0 x"} {
		mustPanic(t, func() { ref.OnRef(ctx, "click", bad, func() {}) })
		mustPanic(t, func() { ref.AttrRef(ctx, "title", bad, "x") })
		if err := ref.TextRef(bad, 1).Render(ctx, &bytes.Buffer{}); err == nil {
			t.Errorf("TextRef(%q) rendered", bad)
		}
	}
}

// decode reads a payload back as the browser does.
func decode(t *testing.T, payload string) []any {
	t.Helper()
	var entries []any
	if err := json.Unmarshal([]byte(payload), &entries); err != nil {
		t.Fatalf("payload %q: %v", payload, err)
	}
	return entries
}

// Scenario "Hostile captured string", in a comment.
func TestHostileStringInComment(t *testing.T) {
	const hostile = "--><script>alert(1)</script><!-- & --!>"
	ctx := ui.NewContext(context.Background())
	got := render(t, ctx, ref.TextRef("0000000a.1", "x", hostile, rx.State(ctx, hostile)))
	if strings.Contains(got, "<script") || strings.Count(got, "--") != 4 {
		t.Fatalf("payload escapes the comment: %s", got)
	}
	payload, ok := strings.CutPrefix(got, "<!--ts$ "+lead()+"0000000a.1 ")
	payload, _, found := strings.Cut(payload, "-->")
	if !ok || !found {
		t.Fatalf("no binding comment in %s", got)
	}
	entries := decode(t, payload)
	signal, _ := entries[1].([]any)
	if entries[0] != hostile || len(signal) != 3 || signal[2] != hostile {
		t.Errorf("decoded %#v, want the hostile string back", entries)
	}
}

// Scenario "Hostile captured string", in an attribute.
func TestHostileStringInAttribute(t *testing.T) {
	const hostile = `"><script>alert(1)</script>&quot;' x="`
	ctx := ui.NewContext(context.Background())
	got := attrsIn(t, ctx, ref.OnRef(ctx, "click", "0000000a.0", func() {}, hostile))
	// <script stays as text inside the quoted value; only a quote could end it.
	if strings.Count(got, `"`) != 2 || strings.Contains(got, "<") {
		t.Fatalf("payload escapes the attribute: %s", got)
	}
	value, ok := strings.CutPrefix(got, ` data-ts-0000000a.0="`)
	value, rest, found := strings.Cut(value, `"`)
	if !ok || !found || rest != "" {
		t.Fatalf("not one attribute: %s", got)
	}
	fields := strings.SplitN(strings.TrimPrefix(html.UnescapeString(value), marker(ctx, "")), " ", 3)
	if len(fields) != 3 || fields[0] != "e" || fields[1] != "click" {
		t.Fatalf("value %q is not `e click PAYLOAD`", value)
	}
	if entries := decode(t, fields[2]); len(entries) != 1 || entries[0] != hostile {
		t.Errorf("decoded %#v, want the hostile string back", entries)
	}
}

func TestBindingErrors(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	other := ui.NewContext(context.Background())
	captures := map[string][]any{
		"map capture":   {map[string]int{}},
		"nil capture":   {nil},
		"int8 signal":   {rx.State(ctx, int8(1))},
		"struct signal": {rx.State(ctx, struct{ x int }{})},
		// A package-level or cached signal: its identity means another
		// signal in this page.
		"signal of another render": {rx.State(other, 1)},
	}
	for name, c := range captures {
		err := ref.TextRef("0000000a.7", "", c...).Render(ctx, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "0000000a.7") {
			t.Errorf("%s: TextRef error %v does not name the binding", name, err)
		}
		if message := mustPanic(t, func() { ref.AttrRef(ctx, "title", "0000000a.7", "", c...) }); !strings.Contains(message, "0000000a.7") {
			t.Errorf("%s: AttrRef panic %q does not name the binding", name, message)
		}
		mustPanic(t, func() { ref.OnRef(ctx, "click", "0000000a.7", func() {}, c...).Items() })
	}
	err := ref.TextRef("0000000a.7", "", rx.State(other, 1)).Render(ctx, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "another render") {
		t.Errorf("error %v does not say the signal is of another render", err)
	}
}

// Text that is only shown and is not valid UTF-8 is written with U+FFFD, as
// the browser would show its bytes: one for each maximal prefix of a valid
// sequence. A signal or a captured value that holds such text is refused.
func TestInvalidUTF8(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	s := rx.State(ctx, "a\xc3|\xe2\x82|\xff\xfe|\xed\xa0\x80|\xf0\x9f\x98")
	const want = "a\ufffd|\ufffd|\ufffd\ufffd|\ufffd\ufffd\ufffd|\ufffd"
	got := render(t, ctx, ref.TextRef("0000000a.7", s.Get(), "x"))
	if w := textMarker("0000000a.7", `["x"]`, want); got != w {
		t.Errorf("got  %q\nwant %q", got, w)
	}
	for _, capture := range []any{s, "\xff"} {
		if err := ref.TextRef("0000000a.7", "", capture).Render(ctx, io.Discard); !errors.Is(err, internalrender.ErrNotUTF8) {
			t.Errorf("a capture that is not valid UTF-8: %v", err)
		}
	}
	if got := attrsIn(t, ctx, ref.StaticAttr("title", s.Get())); got != ` title="`+want+`"` {
		t.Errorf("attribute %q", got)
	}
}

// Inside PlainChildren, as generated around the content of <textarea> and
// <title>, a reactive text has no marker comments, also in a component.
func TestPlainChildren(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	s := rx.State(ctx, "a<b")
	inner := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return ref.TextRef("0000000a.1", s.Get(), s).Render(ctx, w)
	})
	var buf bytes.Buffer
	if err := ref.PlainChildren().Render(templ.WithChildren(ctx, inner), &buf); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != "a&lt;b" {
		t.Errorf("got %q, want the text alone", got)
	}
	// An effect there writes nothing: its comment would show as text.
	buf.Reset()
	effect := ref.EffectRef("0000000a.2", "0000000a.3", nil, nil, []any{s}, nil)
	if err := ref.PlainChildren().Render(templ.WithChildren(ctx, effect), &buf); err != nil || buf.Len() > 0 {
		t.Errorf("effect inside PlainChildren: %q, %v", buf.String(), err)
	}
	if got := render(t, ctx, inner); !strings.HasPrefix(got, "<!--ts$") {
		t.Errorf("outside PlainChildren: %q", got)
	}
}

// onceRuns counts the runs of the tests that pin a line logged once per
// process: each run takes a file part of its references that no run before
// it used, so the tests hold when the binary runs them again (-count=2).
var onceRuns atomic.Uint32

// ownFile returns the file part of references no test and no earlier run
// logged: base, a part no other test uses, plus the number of the run.
func ownFile(base uint32) string { return fmt.Sprintf("%08x", base+onceRuns.Add(1)) }

// TestPlainChildrenLogs logs a marker that lost its updates inside plain
// text once per reference for the whole process, however many requests
// render it, and nothing for static content. Its references are its own,
// so no other test logged them before.
func TestPlainChildrenLogs(t *testing.T) {
	var log strings.Builder
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	file := ownFile(0x0b000000)
	for range 3 { // three requests
		ctx := ui.NewContext(context.Background())
		s := rx.State(ctx, "a")
		children := templ.Join(ref.TextRef(file+".1", s.Get(), s), ref.TextRef(file+".2", s.Get(), s),
			ref.EffectRef(file+".3", file+".4", nil, nil, []any{s}, nil))
		if err := ref.PlainChildren().Render(templ.WithChildren(ctx, children), io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range []string{file + ".1", file + ".2", file + ".3"} {
		if n := strings.Count(log.String(), "ref="+r); n != 1 {
			t.Errorf("%s logged %d times: %s", r, n, log.String())
		}
	}
	log.Reset()
	ctx := ui.NewContext(context.Background())
	if err := ref.PlainChildren().Render(templ.WithChildren(ctx, templ.Raw("static")), io.Discard); err != nil || log.Len() > 0 {
		t.Errorf("static content: %v, log %q", err, log.String())
	}
}

func TestUnrewrittenMarkersFail(t *testing.T) {
	err := rx.Text(1).Render(ui.NewContext(context.Background()), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "rx.Text") || !strings.Contains(err.Error(), "templstack generate") {
		t.Errorf("rx.Text: error %v, want one naming rx.Text and templstack generate", err)
	}
	markers := map[string]templ.Attributer{
		"rx.Attr":  rx.Attr("hidden", true),
		"rx.Attrs": rx.Attrs("hidden", true),
	}
	for name, marker := range markers {
		message := mustPanic(t, func() { attrs(t, marker) })
		if !strings.Contains(message, name+":") || !strings.Contains(message, "templstack generate") {
			t.Errorf("%s: panic %q, want one naming %s and templstack generate", name, message, name)
		}
	}
}

// TestOnRefEventNames refuses at run time the event names that the
// generator refuses: white space of any script, quotes and < > & / =.
func TestOnRefEventNames(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, name := range []string{"", "a b", "a\u00a0b", "a\u2028b", "a\ufeffb", "a\u3000b", "é", `a"`, "a<b"} {
		mustPanic(t, func() { ref.OnRef(ctx, name, "0000000a.0", func() {}) })
	}
	attrsIn(t, ctx, ref.OnRef(ctx, "app:refresh", "0000000a.0", func() {}))
}

// TestCapturesCheckedAgainstTypes registers the capture types of a table
// and renders forms whose captures do not match: a string where the
// expression calls a procedure would make the browser call the procedure it
// names, so it fails the render, naming the reference and the position.
func TestCapturesCheckedAgainstTypes(t *testing.T) {
	ref.RegisterCaptures("0000000c", [][]string{{"si", "p"}, {"si"}, {"t"}})
	ctx := ui.NewContext(context.Background())
	count := rx.State(ctx, 1)
	for name, c := range map[string][]any{
		"string for a procedure": {count, "app.deleteAll"},
		"int for a signal":       {1, "app.deleteAll"},
		"signal of another type": {rx.State(ctx, "x"), "app.deleteAll"},
		"too few":                {count},
	} {
		msg := mustPanic(t, func() { ref.OnRef(ctx, "click", "0000000c.0", func() {}, c...) })
		if !strings.Contains(msg, "0000000c.0") || !strings.Contains(msg, "capture") {
			t.Errorf("%s: panic %q", name, msg)
		}
	}
	if err := ref.TextRef("0000000c.1", 1, "x").Render(ctx, io.Discard); err == nil || !strings.Contains(err.Error(), "capture 0 is a value of type t where the expression takes a signal of type i") {
		t.Errorf("text: %v", err)
	}
	if err := ref.TextRef("0000000c.1", 1, count).Render(ctx, io.Discard); err != nil {
		t.Errorf("matching captures: %v", err)
	}
	if err := ref.TextRef("0000000c.2", "x", "y").Render(ctx, io.Discard); err != nil {
		t.Errorf("plain value: %v", err)
	}
	if msg := mustPanic(t, func() { ref.RegisterCaptures("0000000c", nil) }); !strings.Contains(msg, "twice") {
		t.Errorf("second registration: %q", msg)
	}
}
