package pagetest

import (
	"context"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// key is the expression table of page.templ.
const key = "a7723981"

func renderPage(t *testing.T) (page, token string) {
	t.Helper()
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := Page().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String(), render.From(ctx).Token()
}

// withTokens switches render.MarkerTokens for the rest of the test. Tests
// that use it must not run in parallel.
func withTokens(t *testing.T, on bool) {
	old := render.MarkerTokens
	render.MarkerTokens = on
	t.Cleanup(func() { render.MarkerTokens = old })
}

// lead is the token placeholder and a space where the form selected has
// the token first; tail a space and the placeholder in an end comment.
func lead() string {
	if render.MarkerTokens {
		return rendertest.Placeholder + " "
	}
	return ""
}

func tail() string { return strings.TrimSuffix(" "+lead(), " ") }

// The helpers write the forms as browser/e2e/reactive_e2e_test.go does.
func marker(index, kind, name, payload string) string {
	return ` data-ts-` + key + `.` + index + `="` + html.EscapeString(lead()+kind+" "+name+" "+payload) + `"`
}

func model(payload string) string {
	return ` data-ts-model="` + html.EscapeString(lead()+payload) + `"`
}

func textMarker(index, payload, text string) string {
	return `<!--ts$ ` + lead() + key + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$` + tail() + `-->`
}

// TestPage renders a derived value read by two texts, an effect, a class
// toggle, a style toggle and two bindings, with tokens and without. The
// derived value, identity 3, is written in full in each payload that
// reaches it.
func TestPage(t *testing.T) {
	for _, on := range []bool{true, false} {
		withTokens(t, on)
		page, _ := renderPage(t)
		testPage(t, rendertest.MaskTokens(page))
	}
}

func testPage(t *testing.T, got string) {
	const qty, size, changes = `[0,"i","2"]`, `[1,"t","m"]`, `[2,"i","0"]`
	total := `[3,"=","` + key + `.0",[` + qty + `]]`
	want := `<p>` + textMarker("1", `[`+total+`]`, "6") + `</p>` +
		`<p>` + textMarker("2", `[`+total+`,`+changes+`]`, "6") + `</p>` +
		`<!--ts! ` + lead() + key + `.3 ` + key + `.4 [[` + qty + `],[` + changes + `]]-->` +
		`<div class="card big"` + marker("5", "c", "big", `[`+total+`]`) +
		` style="color:red;"` + marker("6", "y", "color", `[`+qty+`]`) + `></div>` +
		`<input type="number" value="2"` + model(`[`+qty+`]`) + `> ` +
		`<input type="radio" name="size" value="m" checked` + model(`[`+size+`,"m"]`) + `>`
	if got != want {
		t.Errorf("tokens %v: got\n%s\nwant\n%s", render.MarkerTokens, got, want)
	}
}

var (
	comments   = regexp.MustCompile(`<!--(.*?)-->`)
	attributes = regexp.MustCompile(`(data-ts-[^=]+)="([^"]*)"`)
)

// TestPageTokens renders the page with tokens: every marker, comments and
// attributes, carries the render's token, and two renders get different
// tokens. It switches render.MarkerTokens, so it must not run in parallel.
func TestPageTokens(t *testing.T) {
	withTokens(t, true)
	page, token := renderPage(t)
	again, other := renderPage(t)
	if token == other || strings.Contains(again, token) {
		t.Errorf("two renders share the token %s", token)
	}
	found := 0
	for _, m := range comments.FindAllStringSubmatch(page, -1) {
		fields := strings.Fields(m[1])
		if len(fields) < 2 || fields[1] != token {
			t.Errorf("comment %q does not carry the token %s", m[0], token)
		}
		found++
	}
	for _, m := range attributes.FindAllStringSubmatch(page, -1) {
		if !strings.HasPrefix(html.UnescapeString(m[2]), token+" ") {
			t.Errorf("attribute %s=%q does not carry the token %s", m[1], m[2], token)
		}
		found++
	}
	if found != 4+1+4 { // two texts and their ends, an effect, four attributes
		t.Errorf("%d markers in %s", found, page)
	}
}

// TestSpacesAroundReactiveTexts compares the text of reactive values with
// that of the same template with plain values, which templ writes as it
// always does: rewriting an expression keeps the spaces around it.
func TestSpacesAroundReactiveTexts(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var reactive, plain strings.Builder
	if err := Spaces().Render(ctx, &reactive); err != nil {
		t.Fatal(err)
	}
	if err := Plain().Render(ctx, &plain); err != nil {
		t.Fatal(err)
	}
	if got := comments.ReplaceAllString(reactive.String(), ""); got != plain.String() {
		t.Errorf("reactive texts:\n%s\nplain values:\n%s", got, plain.String())
	}
}

// TestShard renders a shard whose template reads its signal argument in an
// if header and has an effect: the effect's value is evaluated once in the
// shard, so a panic fails the render with the effect's reference, and the
// if follows the argument's value.
func TestShard(t *testing.T) {
	render := func(items []int) (string, error) {
		ctx := ui.NewContext(context.Background())
		var b strings.Builder
		err := watch.Component(rx.State(ctx, items)).Render(ctx, &b)
		return rendertest.MaskTokens(b.String()), err
	}
	page, err := render([]int{3})
	if err != nil || !strings.Contains(page, `<p class="some">some</p>`) || !strings.Contains(page, "<!--ts! "+rendertest.Placeholder+" ") ||
		!strings.HasPrefix(page, "<!--ts# "+rendertest.Placeholder+" pagetest.watch ") {
		t.Errorf("shard: %v\n%s", err, page)
	}
	if _, err := render(nil); err == nil || !strings.Contains(err.Error(), "rx: binding 0eca226d.0") || !strings.Contains(err.Error(), "index out of range") {
		t.Errorf("empty slice: error %v, want the effect's panic", err)
	}
}

// TestAttrsPairs renders one Attrs call with two pairs: both attributes
// come out, each with its marker.
func TestAttrsPairs(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := Pairs().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	got := rendertest.MaskTokens(b.String())
	if !strings.Contains(got, ` hidden `) || !strings.Contains(got, ` title="hi" `) {
		t.Errorf("attributes missing in %s", got)
	}
	if n := strings.Count(got, "data-ts-"); n != 2 || !strings.Contains(got, `b hidden`) || !strings.Contains(got, `b title`) {
		t.Errorf("%d markers in %s", n, got)
	}
}

// TestHandlerNeverRunsOnTheServer renders a component whose handler would
// change a signal: the signal is unchanged after the render, and the
// handler's marker is written.
func TestHandlerNeverRunsOnTheServer(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	n := rx.State(ctx, 0)
	var b strings.Builder
	if err := Counter(n).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	if n.Get() != 0 || !strings.Contains(b.String(), "e click") {
		t.Errorf("signal %d after the render of %s", n.Get(), b.String())
	}
}

// TestRefsInALoop renders a ref declared inside a loop for two items: each
// item's element gets a ref of its own, and its handler captures that one.
func TestRefsInALoop(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := Rows([]string{"a", "b"}).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	got := rendertest.MaskTokens(b.String())
	for _, want := range []string{`data-ts-ref="` + lead() + `0"`, `data-ts-ref="` + lead() + `1"`, `e click [0]`, `e click [1]`} {
		if !strings.Contains(got, html.EscapeString(want)) && !strings.Contains(got, want) {
			t.Errorf("%s missing in %s", want, got)
		}
	}
}

// TestBindValue renders bound fields: a select gets no value attribute,
// which it does not have, a text input with a value of its own keeps that
// one alone, a text input without one gets the signal's, a checked
// checkbox keeps its value and gets checked, a value in a conditional
// attribute that is not written leaves the signal's, and a checkbox that
// writes its own checked gets one.
func TestBindValue(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := Fields().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	tags := regexp.MustCompile(`<(select|input)[^>]*>`).FindAllString(b.String(), -1)
	if len(tags) != 6 {
		t.Fatalf("tags %q in %s", tags, b.String())
	}
	for i, want := range []string{``, ` value=""`, ` value="go"`, ` value="yes"`, ` value="go"`, ``} {
		values := regexp.MustCompile(` value="[^"]*"`).FindAllString(tags[i], -1)
		if strings.Join(values, "") != want || !strings.Contains(tags[i], "data-ts-model") {
			t.Errorf("%s: value attributes %q, want %q", tags[i], values, want)
		}
	}
	for _, i := range []int{3, 5} {
		if n := strings.Count(tags[i], " checked"); n != 1 {
			t.Errorf("%s: checked %d times, want once", tags[i], n)
		}
	}
}
