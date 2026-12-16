package ui

import (
	"context"
	"encoding/json/jsontext"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// resourceRowsPage is a page that reads the rows of n and, when captured,
// writes a reactive text whose marker captures the resource and whose read
// is a consumer read (ref.Consumed), as generated code does for a reactive
// read; it also reads the rows of 3 and uiResourceTest.how for the server
// alone.
func resourceRowsPage(n int, captured bool) http.Handler {
	return pageOf(templ.Join(Scripts(), templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_ = resourceRows.Get(ctx, 3)
		_ = resourceHow.Get(ctx, "unread")
		if !captured {
			_, err := io.WriteString(w, strconv.Itoa(len(resourceRows.Get(ctx, n))))
			return err
		}
		return ref.TextRef("0000000a.1", len(resourceRows.Get(ref.Consumed(ctx), n)), resourceRows).Render(ctx, w)
	})))
}

// embedded returns the TYPE and VALUE the page body carries for the
// resource name with args.
func embedded(body, name, args string) (string, jsontext.Value, bool) {
	return render.TableResult(body, render.PageToken(body), name, jsontext.Value(args))
}

// Scenarios "A reactive read" and "A server-only read"; an embedded result equals the endpoint's item for
// the same arguments, byte for byte once escaped as the comment escapes it.
func TestResourceEmbedded(t *testing.T) {
	body := getPage(resourceRowsPage(2, true), "/", nil).Body.String()
	typ, value, ok := embedded(body, "uiResourceTest.rows", `["2"]`)
	if !ok || typ != "[{ID:i,Title:t}]" {
		t.Fatalf("not carried: %s", body)
	}
	if _, _, ok := embedded(body, "uiResourceTest.rows", `["3"]`); ok {
		t.Error("a read the server alone made is carried beside a consumer read of the resource")
	}
	if _, _, ok := embedded(body, "uiResourceTest.how", `["unread"]`); ok {
		t.Error("a resource no marker captures is carried")
	}
	if strings.Contains(body, "<-->") {
		t.Errorf("a title is not escaped in the comment: %s", body)
	}
	item := postResource("uiResourceTest.rows", `[["2"]]`, nil).Body.String()
	item = item[1 : len(item)-1] // the one item
	if got, want := render.CommentEscaper.Replace(item), `["`+typ+`",`+string(value)+`]`; got != want {
		t.Errorf("endpoint item %s\n      embedded %s", got, want)
	}
	if body := getPage(resourceRowsPage(2, false), "/", nil).Body.String(); strings.Contains(body, `"r":`) {
		t.Errorf("a page without a consumer carries results: %s", body)
	}
}

// A captured resource is written as its name, with the words of its
// options.
func TestResourceCapture(t *testing.T) {
	ctx := NewContext(context.Background())
	var b strings.Builder
	if err := ref.TextRef("0000000a.1", "x", resourceRows, resourceDebounced).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	if want := `["uiResourceTest.rows",["uiResourceTest.debounced","debounce=300"]]`; !strings.Contains(b.String(), " 0000000a.1 "+want+"-->") {
		t.Errorf("marker %s, want payload %s", b.String(), want)
	}
}

// resourceEmbedShard shows a constant text whose marker captures the rows
// of n: its answer differs by the carried result only.
var resourceEmbedShard = NewShard1("uiResourceTest.embedShard", func(n int) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_ = resourceRows.Get(ref.Consumed(ctx), n)
		return ref.TextRef("0000000a.1", "same", resourceRows).Render(ctx, w)
	})
})

// A shard's render again carries its own results, which its digest
// covers.
func TestResourceEmbeddedInAShard(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, shardPath+"uiResourceTest.embedShard", nil)
	answer := func(n int) shardAnswer {
		a, err := renderShardAnswer(r, "uiResourceTest.embedShard", lookupShard("uiResourceTest.embedShard"),
			shardInput{instance: "1", args: []shardArg{{value: reflect.ValueOf(n)}}}, "")
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	one, two := answer(1), answer(2)
	if _, _, ok := render.TableResult(string(one.html), one.token, "uiResourceTest.rows", jsontext.Value(`["1"]`)); !ok {
		t.Errorf("not carried: %s", one.html)
	}
	if one.digest == two.digest {
		t.Error("the digest does not cover the results")
	}
}

// Scenario "A static read beside a consumer read": a read the server alone
// makes publishes neither its arguments nor its result, whatever other
// reads of the resource the browser follows; a set read both ways runs once
// and is carried once.
func TestResourceEmbeddedPerRead(t *testing.T) {
	before := resourceRuns.Load()
	page := pageOf(templ.Join(Scripts(), templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_ = resourceHow.Get(ctx, "secret-argument")
		_ = resourceHow.Get(ctx, "both ways")
		_ = resourceHow.Get(ref.Consumed(ctx), "both ways")
		return ref.TextRef("0000000a.1", resourceHow.Get(ref.Consumed(ctx), "public-argument"), resourceHow).Render(ctx, w)
	})))
	body := getPage(page, "/", nil).Body.String()
	if strings.Contains(body, "secret-argument") {
		t.Errorf("the static read is published: %s", body)
	}
	if _, _, ok := embedded(body, "uiResourceTest.how", `["public-argument"]`); !ok {
		t.Errorf("the consumer read is not carried: %s", body)
	}
	if strings.Count(body, `both ways`) != 2 { // ARGS and VALUE, once
		t.Errorf("a set read both ways: %s", body)
	}
	if runs := resourceRuns.Load() - before; runs != 3 {
		t.Errorf("%d runs, want 3", runs)
	}
}
