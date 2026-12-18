package rx_test

import (
	"context"
	"html"
	"log/slog"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// e escapes an attribute value as templ writes it.
func e(s string) string { return html.EscapeString(s) }

func TestEffectRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	count, changes := rx.State(ctx, 2), rx.State(ctx, 0)
	got := render(t, ctx, ref.EffectRef("0000000a.6", "0000000a.7", nil, func(int) { t.Error("apply ran on the server") },
		[]any{count}, []any{changes}))
	if want := `<!--ts! ` + lead() + `0000000a.6 0000000a.7 [[[0,"i","2"]],[[1,"i","0"]]]-->`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	// A hostile capture cannot end the comment.
	got = render(t, ctx, ref.EffectRef("0000000a.6", "0000000a.7", nil, nil, []any{"--><script>"}, nil))
	if want := `<!--ts! ` + lead() + `0000000a.6 0000000a.7 [["\u002d\u002d\u003e\u003cscript\u003e"],[]]-->`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	var buf strings.Builder
	if err := ref.EffectRef("bad", "0000000a.7", nil, nil, nil, nil).Render(ctx, &buf); err == nil {
		t.Error("EffectRef accepted a bad reference")
	}
}

func TestClassRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	open, wide := rx.State(ctx, true), rx.State(ctx, false)
	got := attrs(t, ref.ClassRef(ctx, "card shadow",
		ref.Toggle("active", "0000000a.3", open.Get(), open),
		ref.Toggle("wide", "0000000a.4", wide.Get(), wide),
		ref.Toggle("fixed", "", true),
		ref.Toggle("never", "", false)))
	want := ` class="card shadow active fixed"` +
		` data-ts-0000000a.3="` + e(marker(ctx, `c active [[0,"b",true]]`)) + `"` +
		` data-ts-0000000a.4="` + e(marker(ctx, `c wide [[1,"b",false]]`)) + `"`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	// Only static toggles: no marker. Nothing on: no attribute.
	if got := attrs(t, ref.ClassRef(ctx, "", ref.Toggle("x", "", false))); got != "" {
		t.Errorf("got %q, want nothing", got)
	}
	// Utility-class syntax is a valid name, Tailwind's variants and
	// arbitrary values included.
	for _, name := range []string{"md:w-1/2", "w-[50%]", "-mt-px", "_x", "a.b", "-", "1st", "-1x", "a;b", "2xl:flex", "@md:flex"} {
		if got := attrs(t, ref.ClassRef(ctx, "", ref.Toggle(name, "", true))); got != ` class="`+name+`"` {
			t.Errorf("name %q: got %s", name, got)
		}
	}
	for _, name := range []string{"", "two words", "tab\tname", `a"><b`, "é", "a\\b", "a<b", "a'b", "a`b", "a\x7fb", "a\u2028b"} {
		if msg := mustPanic(t, func() { ref.ClassRef(ctx, "", ref.Toggle(name, "", true)) }); !strings.Contains(msg, "not a class name") {
			t.Errorf("name %q: panic %q", name, msg)
		}
	}
	for _, static := range []string{" card", "card ", "card  shadow", "card\tshadow", "card<", `a"b`, "card card"} {
		if msg := mustPanic(t, func() { ref.ClassRef(ctx, static) }); !strings.Contains(msg, "static classes") {
			t.Errorf("static %q: panic %q", static, msg)
		}
	}
	// The browser would remove a static class when its toggle turns off.
	for _, toggles := range [][]ref.ClassToggle{
		{ref.Toggle("card", "", false)},
		{ref.Toggle("x", "", true), ref.Toggle("x", "0000000a.3", false, open)},
	} {
		if msg := mustPanic(t, func() { ref.ClassRef(ctx, "card", toggles...) }); !strings.Contains(msg, "both static and toggled") {
			t.Errorf("panic %q", msg)
		}
	}
}

// TestClassBesideAPlainClassAttribute shows what rx cannot prevent: an
// element with a class attribute of its own and a ClassRef gets two class
// attributes. The HTML parser keeps the first and drops the second, so the
// static classes win and the browser's toggles act on them alone. The
// generator must refuse Class on an element that has a class attribute.
func TestClassBesideAPlainClassAttribute(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	got := attrs(t, ref.Group(templ.OrderedAttributes{{Key: "class", Value: "plain"}}, ref.ClassRef(ctx, "card")))
	if got != ` class="plain" class="card"` {
		t.Errorf("got %s", got)
	}
}

func TestStyleRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	pct := rx.State(ctx, 30.0)
	got := attrs(t, ref.StyleRef(ctx, "color: red; margin: calc(1px + 2%); background-color: rgb(1, 2, 3);",
		ref.Prop("width", "0000000a.4", rx.Format(pct.Get())+"%", pct),
		ref.Prop("--accent", "", "#0a0"),
		ref.Prop("margin-top", "0000000a.5", "", pct)))
	want := ` style="color:red;margin:calc(1px + 2%);background-color:rgb(1, 2, 3);width:30%;--accent:#0a0;"` +
		` data-ts-0000000a.4="` + e(marker(ctx, `y width [[0,"f","30"]]`)) + `"` +
		` data-ts-0000000a.5="` + e(marker(ctx, `y margin-top [[0,"f","30"]]`)) + `"`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := attrs(t, ref.StyleRef(ctx, "", ref.Prop("width", "", ""))); got != "" {
		t.Errorf("got %q, want nothing", got)
	}
}

// TestStyleInjection passes the payloads of the security review. A value
// outside the alphabet is left out, logged by property only and once per
// property and reference, and the marker stays, so the browser applies the
// same rule on updates.
func TestStyleInjection(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var log strings.Builder
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(old)
	// The refusal is logged once per property and reference for the whole
	// process: the reference is this run's own.
	r := ownFile(0x0c000000) + ".4"
	for i, value := range []string{
		"url(a);position:fixed;inset:0;background:url(https://evil/p)",
		`"Arial", sans-serif`,
		`x" onclick="y`,
		"expression(alert(1))",
		"var(--x)",
		"a\\62 c",
		"a/b", "a<b", "a,b", "a;b",
		strings.Repeat("a", 201),
	} {
		log.Reset()
		got := attrs(t, ref.StyleRef(ctx, "color: red", ref.Prop("background-image", r, value, "x")))
		if want := ` style="color:red;" data-ts-` + r + `="` + e(marker(ctx, `y background-image ["x"]`)) + `"`; got != want {
			t.Errorf("value %q: got %s", value, got)
		}
		logged := strings.Contains(log.String(), "level=WARN") && strings.Contains(log.String(), "property=background-image")
		if logged != (i == 0) || (len(value) > 3 && strings.Contains(log.String(), value[:4])) {
			t.Errorf("value %q: log %q", value, log.String())
		}
	}
	if got := attrs(t, ref.StyleRef(ctx, "", ref.Prop("width", "", strings.Repeat("9", 200)))); !strings.Contains(got, "width:") {
		t.Errorf("200 bytes refused: %s", got)
	}
	// Custom properties are case-sensitive: the name is written as given.
	if got, want := attrs(t, ref.StyleRef(ctx, "", ref.Prop("--cardId", "", "1"), ref.Prop("--cardid", "", "2"))), ` style="--cardId:1;--cardid:2;"`; got != want {
		t.Errorf("custom properties: got %s, want %s", got, want)
	}
	for _, name := range []string{"", "wid th", "Width", "-webkit-x", "-", "--", "--a b", "--a;b", "--a:b", `--a"`, "--é", "1x", "a;b", "a_b"} {
		if msg := mustPanic(t, func() { ref.StyleRef(ctx, "", ref.Prop(name, "", "1px")) }); !strings.Contains(msg, "not a CSS property name") {
			t.Errorf("name %q: panic %q", name, msg)
		}
	}
	for _, static := range []string{"color", "Color: red", "background: url(x)", "background: URL(x)", `font-family: "Arial"`,
		"color: red; x", `color: red\9`, "color: red</style>", "a: b/c"} {
		if msg := mustPanic(t, func() { ref.StyleRef(ctx, static) }); !strings.Contains(msg, "static declaration") {
			t.Errorf("static %q: panic %q", static, msg)
		}
	}
}

func TestBind(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, tc := range []struct {
		a    templ.Attributer
		want string
	}{
		{ref.BindRef(ctx, rx.State(ctx, `Ana "<&`)), ` value="` + e(`Ana "<&`) + `" data-ts-model="` + e(lead()+`[[0,"t","Ana \"<&"]]`) + `"`},
		{ref.BindRef(ctx, rx.State(ctx, 3)), ` value="3" data-ts-model="` + e(lead()+`[[1,"i","3"]]`) + `"`},
		{ref.BindRef(ctx, rx.State(ctx, 1.5)), ` value="1.5" data-ts-model="` + e(lead()+`[[2,"f","1.5"]]`) + `"`},
		{ref.BindRef(ctx, rx.State(ctx, 1e21)), ` value="1e+21" data-ts-model="` + e(lead()+`[[3,"f","1e+21"]]`) + `"`},
		{ref.BindRef(ctx, rx.State(ctx, true)), ` checked data-ts-model="` + e(lead()+`[[4,"b",true]]`) + `"`},
		{ref.BindRef(ctx, rx.State(ctx, false)), ` data-ts-model="` + e(lead()+`[[5,"b",false]]`) + `"`},
	} {
		if got := attrs(t, tc.a); got != tc.want {
			t.Errorf("got  %s\nwant %s", got, tc.want)
		}
	}
}

func TestBindGroup(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	choice := rx.State(ctx, "a")
	if got, want := attrs(t, ref.BindGroupRef(ctx, choice, "a")), ` value="a" checked data-ts-model="`+e(lead()+`[[0,"t","a"],"a"]`)+`"`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got, want := attrs(t, ref.BindGroupRef(ctx, choice, `b"`)), ` value="b&#34;" data-ts-model="`+e(lead()+`[[0,"t","a"],"b\""]`)+`"`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// TestSeveralOnOneElement checks that the attributes of several forms on
// one element keep the order of the spreads.
func TestSeveralOnOneElement(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	on := rx.State(ctx, true)
	got := attrs(t, ref.Group(
		ref.ClassRef(ctx, "box", ref.Toggle("on", "0000000a.1", true, on)),
		ref.StyleRef(ctx, "", ref.Prop("color", "0000000a.2", "red", on)),
		ref.BindRef(ctx, on),
	))
	want := ` class="box on" data-ts-0000000a.1="` + e(marker(ctx, `c on [[0,"b",true]]`)) + `"` +
		` style="color:red;" data-ts-0000000a.2="` + e(marker(ctx, `y color [[0,"b",true]]`)) + `"` +
		` checked data-ts-model="` + e(lead()+`[[0,"b",true]]`) + `"`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestUnrewrittenReactivityFails(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for name, f := range map[string]func(){
		"Class":     func() { rx.Class("card", "on", true).Items() },
		"Style":     func() { rx.Style("", "width", "1px").Items() },
		"Bind":      func() { rx.Bind(rx.State(ctx, "")).Items() },
		"BindGroup": func() { rx.BindGroup(rx.State(ctx, ""), "a").Items() },
		"BindAt":    func() { rx.BindAt(rx.State(ctx, []noted{}), 1, "Note").Items() },
		"BindField": func() { rx.BindField(rx.State(ctx, noted{}), "Note").Items() },
	} {
		if msg := mustPanic(t, f); !strings.Contains(msg, "rx."+name) || !strings.Contains(msg, "templstack generate") {
			t.Errorf("%s: panic %q", name, msg)
		}
	}
	var buf strings.Builder
	err := rx.Effect(1, func(int) {}).Render(ui.NewContext(context.Background()), &buf)
	if err == nil || !strings.Contains(err.Error(), "rx.Effect") || !strings.Contains(err.Error(), "templstack generate") {
		t.Errorf("Effect: %v", err)
	}
}

// noted is a row of a keyed binding.
type noted struct {
	Key  int
	Note string
}

// TestBindAtOfAnotherRender is TestBindOfAnotherRender for a keyed binding
// and a field binding: the message names BindAt or BindField.
func TestBindAtOfAnotherRender(t *testing.T) {
	for _, on := range []bool{true, false} {
		withTokens(t, on)
		other := rx.State(ui.NewContext(context.Background()), []noted{{Key: 1}})
		otherStruct := rx.State(ui.NewContext(context.Background()), noted{Key: 1})
		ctx := ui.NewContext(context.Background())
		for name, c := range map[string]struct {
			f    func()
			call string
		}{
			"BindAtRef":           {func() { ref.BindAtRef(ctx, other, 1, "Note") }, "rx.BindAt: "},
			"BindAtContentRef":    {func() { ref.BindAtContentRef(ctx, other, 1, "Note") }, "rx.BindAt: "},
			"BindFieldRef":        {func() { ref.BindFieldRef(ctx, otherStruct, "Note") }, "rx.BindField: "},
			"BindFieldContentRef": {func() { ref.BindFieldContentRef(ctx, otherStruct, "Note") }, "rx.BindField: "},
		} {
			if msg := mustPanic(t, c.f); !strings.Contains(msg, "another render") || !strings.HasPrefix(msg, c.call) {
				t.Errorf("%s, tokens %v: panic %q", name, on, msg)
			}
		}
	}
}

// TestBindOfAnotherRender binds a signal created by another render, as a
// package variable or a cached component would hold it: the render fails,
// with tokens and without, instead of binding a foreign identity.
func TestBindOfAnotherRender(t *testing.T) {
	for _, on := range []bool{true, false} {
		withTokens(t, on)
		other := rx.State(ui.NewContext(context.Background()), "x")
		ctx := ui.NewContext(context.Background())
		for name, f := range map[string]func(){
			"BindRef":      func() { ref.BindRef(ctx, other) },
			"BindGroupRef": func() { ref.BindGroupRef(ctx, other, "x") },
		} {
			// The message names the call the template wrote, Bind.
			if msg := mustPanic(t, f); !strings.Contains(msg, "another render") || !strings.HasPrefix(msg, "rx.Bind: ") {
				t.Errorf("%s, tokens %v: panic %q", name, on, msg)
			}
		}
	}
}

// TestEffectValuePanics evaluates the effect's value on the server: an
// expression that panics fails the render with the effect's reference,
// instead of failing only in the browser.
func TestEffectValuePanics(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	items := rx.State(ctx, []int{})
	value := func() any { return items.Get()[0] }
	var buf strings.Builder
	err := ref.EffectRef("0000000a.6", "0000000a.7", value, func(int) {}, []any{items}, nil).Render(ctx, &buf)
	if err == nil || !strings.Contains(err.Error(), "rx: binding 0000000a.6") || !strings.Contains(err.Error(), "index out of range") {
		t.Errorf("error %v, want one naming the binding and the panic", err)
	}
	ran := 0
	if err := ref.EffectRef("0000000a.6", "0000000a.7", func() any { ran++; return 1 }, nil, nil, nil).Render(ctx, &buf); err != nil || ran != 1 {
		t.Errorf("value ran %d times, %v; want once", ran, err)
	}
}

// TestBindFromGoCode calls Bind from Go code outside a template, where the
// generator does not rewrite it: the message names both causes and the
// form to write there.
func TestBindFromGoCode(t *testing.T) {
	helper := func(s rx.Signal[string]) templ.Attributer { return rx.Bind(s) }
	msg := mustPanic(t, func() { helper(rx.State(ui.NewContext(context.Background()), "")).Items() })
	for _, want := range []string{"rx.Bind:", "templstack generate", "outside a template", "ref.BindRef(ctx, s)"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message %q does not hold %q", msg, want)
		}
	}
	msg = mustPanic(t, func() { rx.Class("", "on", true).Items() })
	if !strings.Contains(msg, "outside a template") || !strings.Contains(msg, "has to stand in a template") {
		t.Errorf("Class: message %q", msg)
	}
}

// TestBindAtFromGoCode calls BindAt and BindField from Go code outside a
// template: the message names the form to write there.
func TestBindAtFromGoCode(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	keyed := func(s rx.Signal[[]noted]) templ.Attributer { return rx.BindAt(s, 1, "Note") }
	field := func(s rx.Signal[noted]) templ.Attributer { return rx.BindField(s, "Note") }
	for _, c := range []struct {
		f    func()
		want []string
	}{
		{func() { keyed(rx.State(ctx, []noted{})).Items() }, []string{"rx.BindAt:", "ref.BindAtRef(ctx, rows, key, field)"}},
		{func() { field(rx.State(ctx, noted{})).Items() }, []string{"rx.BindField:", "ref.BindFieldRef(ctx, s, field)"}},
	} {
		msg := mustPanic(t, c.f)
		for _, want := range append(c.want, "templstack generate", "outside a template") {
			if !strings.Contains(msg, want) {
				t.Errorf("message %q does not hold %q", msg, want)
			}
		}
	}
}

// TestBindContentRef binds a textarea: the marker alone, without the value
// attribute, which does nothing on a textarea.
func TestBindContentRef(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	if got, want := attrsIn(t, ctx, ref.BindContentRef(ctx, rx.State(ctx, "hi"))), ` data-ts-model="`+e(lead()+`[[0,"t","hi"]]`)+`"`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// TestStylePropertyNames accepts custom properties and names with digits at
// render, and refuses the others with a message that says what a name holds.
func TestStylePropertyNames(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, name := range []string{"--accent-2", "margin-top", "grid-area-2", "--a1", "line-height2", "--2col", "--cardId", "--card_id"} {
		if got := attrsIn(t, ctx, ref.StyleRef(ctx, "", ref.Prop(name, "", "1px"))); got != ` style="`+name+`:1px;"` {
			t.Errorf("%s: got %s", name, got)
		}
	}
	for _, name := range []string{"2col", "--card id", "Margin", "a_b"} {
		msg := mustPanic(t, func() { ref.StyleRef(ctx, "", ref.Prop(name, "", "1px")) })
		if !strings.Contains(msg, "not a CSS property name") || !strings.Contains(msg, "letters, digits and hyphens") {
			t.Errorf("%s: message %q", name, msg)
		}
	}
}
