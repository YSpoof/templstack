package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// signalTablePage renders a document around the body content that write gives,
// with the runtime's script element in its head.
func signalTablePage(t *testing.T, body func(ctx context.Context, w io.Writer) error) string {
	t.Helper()
	rec := httptest.NewRecorder()
	Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, _ = io.WriteString(w, `<!DOCTYPE html><html><head>`)
			if err := Scripts().Render(ctx, w); err != nil {
				return err
			}
			_, _ = io.WriteString(w, `</head><body>`)
			if err := body(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, `</body></html>`)
			return err
		})
	}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

// signalTableComments returns the signal tables of html.
var signalTableComments = regexp.MustCompile(`<!--ts= [^>]*-->`)

// Scenarios "Counter page" and "Signal in a page binding": one table with
// the page's token directly before </body>, the marker holding [0].
func TestSignalTableCounterPage(t *testing.T) {
	withTokens(t, true)
	page := signalTablePage(t, func(ctx context.Context, w io.Writer) error {
		count := rx.State(ctx, 3)
		_, _ = io.WriteString(w, `<button`)
		if err := templruntime.RenderAttributes(ctx, w, w, "button", ref.OnRef(ctx, "click", "0000000a.0", func() {}, count)); err != nil {
			return err
		}
		_, _ = io.WriteString(w, `>+</button>`)
		return ref.TextRef("0000000a.1", count.Get(), count).Render(ctx, w)
	})
	token := render.PageToken(page)
	tables := signalTableComments.FindAllString(page, -1)
	if want := `<!--ts= ` + token + ` {"s":[[0,"i","3"]]}-->`; len(tables) != 1 || tables[0] != want || !strings.HasSuffix(page, want+`</body></html>`) {
		t.Errorf("tables %q, want one %s before </body>:\n%s", tables, want, page)
	}
	if !strings.Contains(page, ` e click [[0]]"`) || !strings.Contains(page, ` 0000000a.1 [[0]]-->3<`) {
		t.Errorf("the markers do not refer to the table:\n%s", page)
	}
}

// Scenario "Page without captures": no table, and the bytes of a render
// without one.
func TestSignalTablePageWithoutCaptures(t *testing.T) {
	withTokens(t, false)
	page := signalTablePage(t, func(ctx context.Context, w io.Writer) error {
		return ref.TextRef("0000000a.1", "plain", "plain").Render(ctx, w)
	})
	if want := `<body><!--ts$ 0000000a.1 ["plain"]-->plain<!--/ts$--></body></html>`; !strings.HasSuffix(page, want) || strings.Contains(page, "ts=") {
		t.Errorf("page\n%s\nwant\n%s", page, want)
	}
}

// Scenario "Body end tag in raw text": a </body> in a script, a textarea,
// a noscript and the like is text; the table stands before the real one.
func TestSignalTableBodyEndInRawText(t *testing.T) {
	withTokens(t, false)
	for _, tail := range []string{
		`<script>let s = "</body>";</script>`,
		`<textarea></body></textarea>`,
		`<noscript></body></noscript>`,
		`<style>/* </body> */</style>`,
		`<title></BODY ></title>`,
		`<!-- </body> -->`,
		`<p title="</body>">x</p>`,
	} {
		page := signalTablePage(t, func(ctx context.Context, w io.Writer) error {
			if err := ref.TextRef("0000000a.1", 1, rx.State(ctx, 1)).Render(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, tail)
			return err
		})
		if want := tail + `<!--ts= {"s":[[0,"i","1"]]}--></body></html>`; !strings.HasSuffix(page, want) {
			t.Errorf("%s: the table is not before the real </body>:\n%s", tail, page)
		}
	}
}

// Scenario "Set between two markers": the table holds the first written
// value; the second text shows the new one as rendered.
func TestSignalTableSetBetweenMarkers(t *testing.T) {
	withTokens(t, false)
	page := signalTablePage(t, func(ctx context.Context, w io.Writer) error {
		n := rx.State(ctx, 1)
		if err := ref.TextRef("0000000a.1", n.Get(), n).Render(ctx, w); err != nil {
			return err
		}
		n.Set(2)
		return ref.TextRef("0000000a.1", n.Get(), n).Render(ctx, w)
	})
	if want := `<!--ts$ 0000000a.1 [[0]]-->1<!--/ts$--><!--ts$ 0000000a.1 [[0]]-->2<!--/ts$--><!--ts= {"s":[[0,"i","1"]]}--></body>`; !strings.Contains(page, want) {
		t.Errorf("page\n%s\nwant\n%s", page, want)
	}
}

// Two heads that differ only in what their reactive attributes rendered
// compare unequal: the values are not in the head's markers any longer,
// but the rendered attribute is.
func TestSignalTableHeadDigest(t *testing.T) {
	digest := func(color string) string {
		page := signalTableHead(t, color)
		m := regexp.MustCompile(`data-templstack-head="([0-9a-f]{24})"`).FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("no head digest in %s", page)
		}
		return m[1]
	}
	if digest("red") == digest("blue") {
		t.Error("two heads with different rendered values have one digest")
	}
	if digest("red") != digest("red") {
		t.Error("two renders of one head have two digests")
	}
}

// signalTableHead is a page whose head holds a meta whose content is a
// signal's value.
func signalTableHead(t *testing.T, color string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			c := rx.State(ctx, color)
			_, _ = io.WriteString(w, `<!DOCTYPE html><html><head><meta name="theme-color"`)
			if err := templruntime.RenderAttributes(ctx, w, w, "meta", ref.AttrRef(ctx, "content", "0000000a.0", c.Get(), c)); err != nil {
				return err
			}
			_, _ = io.WriteString(w, `>`)
			if err := Scripts().Render(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, `</head><body></body></html>`)
			return err
		})
	}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	return rec.Body.String()
}

// The shards of the tests below: one whose argument is a page signal and
// whose content creates a scoped one, one without signals, and one that
// places a deferred shard whose fallback captures a signal of its own.
var (
	tableShard = NewShard1("uiTableTest.card", func(q rx.Signal[string]) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			n := rx.State(ctx, 0)
			if err := ref.TextRef("0000000a.1", q.Get(), q).Render(ctx, w); err != nil {
				return err
			}
			return ref.TextRef("0000000a.2", n.Get(), n).Render(ctx, w)
		})
	})
	tablePlain = NewShard0("uiTableTest.plain", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return ref.TextRef("0000000a.1", "x", "x").Render(ctx, w)
		})
	})
	tableInner = NewShard0("uiTableTest.inner", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "inner")
			return err
		})
	})
	tableOuter = NewShard0("uiTableTest.outer", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			fallback := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				waiting := rx.State(ctx, "only in the fallback")
				return ref.TextRef("0000000a.3", waiting.Get(), waiting).Render(ctx, w)
			})
			if err := tableInner.Defer(fallback).Render(ctx, w); err != nil {
				return err
			}
			kept := rx.State(ctx, 7)
			return ref.TextRef("0000000a.4", kept.Get(), kept).Render(ctx, w)
		})
	})
)

// Scenario "Table of the answer": the answer ends with one table, with the
// header's token, holding the argument and the scoped signal.
func TestSignalTableShardAnswer(t *testing.T) {
	withTokens(t, true)
	rw := postShard("uiTableTest.card", `{"instance":"1","args":[[0,"t","go"]],"signals":{}}`, nil)
	token := rw.Header().Get("X-Templstack-Token")
	body := rw.Body.String()
	want := `<!--ts$ ` + token + ` 0000000a.1 [[0]]-->go<!--/ts$ ` + token + `-->` +
		`<!--ts$ ` + token + ` 0000000a.2 [["1:0"]]-->0<!--/ts$ ` + token + `-->` +
		`<!--ts= ` + token + ` {"s":[[0,"t","go"],["1:0","i","0"]]}-->`
	if rw.Code != http.StatusOK || body != want {
		t.Errorf("%d %s\nwant\n%s", rw.Code, body, want)
	}
	// Scenario "Content without signals".
	plain := postShard("uiTableTest.plain", `{"instance":"1","args":[],"signals":{}}`, nil)
	if strings.Contains(plain.Body.String(), "ts=") {
		t.Errorf("a table in %s", plain.Body)
	}
}

// Scenario "Marker of a discarded fallback": a deferred shard rendered in
// place leaves its fallback out of the table; identities still advance.
func TestSignalTableDiscardedFallback(t *testing.T) {
	withTokens(t, false)
	rw := postShard("uiTableTest.outer", `{"instance":"1","args":[],"signals":{}}`, nil)
	body := rw.Body.String()
	if strings.Contains(body, "only in the fallback") || !strings.HasSuffix(body, `<!--ts= {"s":[["1:1","i","7"]]}-->`) {
		t.Errorf("%d %s", rw.Code, body)
	}
}

// Scenario "Static output": a render through NewContext writes captures
// inline, as before, and no table.
func TestSignalTableStaticOutput(t *testing.T) {
	withTokens(t, false)
	ctx := NewContext(context.Background())
	var b strings.Builder
	count := rx.State(ctx, 0)
	if err := templ.Join(Scripts(), ref.TextRef("0000000a.1", count.Get(), count)).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); !strings.HasSuffix(got, `<!--ts$ 0000000a.1 [[0,"i","0"]]-->0<!--/ts$-->`) || strings.Contains(got, "ts=") {
		t.Errorf("static output %s", got)
	}
}

// Two requests that render the same page at once never share a table:
// each holds the value of its own request (run under -race too).
func TestSignalTableConcurrentRenders(t *testing.T) {
	withTokens(t, false)
	page := Page(func(r *http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			q := rx.State(ctx, r.URL.Query().Get("q"))
			for range 50 {
				if err := ref.TextRef("0000000a.1", q.Get(), q).Render(ctx, w); err != nil {
					return err
				}
			}
			return nil
		})
	})
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			q := "v" + string(rune('a'+i))
			rec := httptest.NewRecorder()
			page.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?q="+q, nil))
			if want := `<!--ts= {"s":[[0,"t","` + q + `"]]}-->`; !strings.HasSuffix(rec.Body.String(), want) || strings.Count(rec.Body.String(), "<!--ts=") != 1 {
				t.Errorf("%s: %s", q, rec.Body.String())
			}
		})
	}
	wg.Wait()
}
