package gate

// What the gate measurement is made of: the subjects (a page and the
// resource behind it), the requests as the framework's own test client forms
// them, the splitting of an answer, and the benchmarks every family shares.

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gate/data"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

// subject is a page and the resource call that answers its data.
type subject struct {
	name     string
	path     string
	resource any
	args     []any
}

var subjects = []subject{
	{"rows50", "/rows/50", data.List, []any{50}},
	{"rows500", "/rows/500", data.List, []any{500}},
	{"rows5000", "/rows/5000", data.List, []any{5000}},
	{"item7", "/item/7", data.Item, []any{7}},
	{"small", "/small", data.Greeting, nil},
}

// framePath is the page whose navigation stands for the layouts' render
// around an empty region: the layout and a heading, no resource read.
const framePath = "/"

// request is a request as the test client sent it, to send again.
type request struct {
	r    *http.Request
	body []byte
}

// capture returns the request that send makes through a client of h.
func capture(tb testing.TB, h http.Handler, send func(c *uitest.Client)) request {
	tb.Helper()
	var got request
	spy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.body, _ = io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(got.body))
		got.r = r.WithContext(context.Background())
		h.ServeHTTP(w, r)
	})
	send(uitest.New(tb, spy))
	if got.r == nil {
		tb.Fatal("capture: no request reached the handler")
	}
	return got
}

// new returns a fresh copy of the request, whose body reads from the start.
func (q request) new() *http.Request {
	r := q.r.WithContext(context.Background())
	r.Body = io.NopCloser(bytes.NewReader(q.body))
	return r
}

// requests are the five requests of a subject.
type requests struct{ document, navigation, resource, data, view request }

// requestsOf forms the requests of s: the document load and the runtime's
// navigation in place of its page, the call of its resource, the page
// data request with the one read the page makes, and the navigation the
// browser renders (viewRequest), which it turns on
// (ui.ServerNavigation(false)) until tb ends.
func requestsOf(tb testing.TB, h http.Handler, s subject) requests {
	tb.Helper()
	ui.ServerNavigation(false)
	tb.Cleanup(func() { ui.ServerNavigation(true) })
	q := requests{
		document:   capture(tb, h, func(c *uitest.Client) { c.Get(s.path) }),
		navigation: capture(tb, h, func(c *uitest.Client) { c.Navigate(s.path) }),
		resource:   capture(tb, h, func(c *uitest.Client) { c.Resource(s.resource, s.args...) }),
		data: capture(tb, h, func(c *uitest.Client) {
			if a := c.PageData(s.path, uitest.Read(s.resource, s.args...)); a.Item(0).Status != http.StatusOK {
				tb.Fatalf("%s: page data item status %d", s.path, a.Item(0).Status)
			}
		}),
	}
	q.view = viewRequest(tb, h, q)
	return q
}

// frameAttr is the frame digest on a page's script element.
var frameAttr = regexp.MustCompile(` data-templstack-frame="([0-9a-f]{32})"`)

// viewRequest forms the navigation the browser renders of the page of q:
// its page data request with the headers the runtime adds
// (browser/navigateView.js), from a page on screen of the frame its
// navigation answer announces, without a visitor.
func viewRequest(tb testing.TB, h http.Handler, q requests) request {
	tb.Helper()
	m := frameAttr.FindSubmatch(answerOf(tb, h, q.navigation))
	if m == nil {
		tb.Fatalf("%s: no frame digest", q.navigation.r.URL.Path)
	}
	r := q.data.r.Clone(context.Background())
	r.Header.Set("X-Templstack-Navigate", "1")
	r.Header.Set("X-Templstack-Frame", string(m[1]))
	r.Header.Set("X-Templstack-Visitor", "")
	return request{r, q.data.body}
}

// viewAnswerOf returns the body of the handler's answer to q, a view
// navigation, which must be the frame document.
func viewAnswerOf(tb testing.TB, h http.Handler, q request) []byte {
	tb.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, q.new())
	if w.Code != http.StatusOK || w.Header().Get("X-Templstack-View") != "1" {
		tb.Fatalf("%s: status %d, %v: no frame document", q.r.URL.RequestURI(), w.Code, w.Header())
	}
	return w.Body.Bytes()
}

// frameRequest forms the navigation in place of framePath.
func frameRequest(tb testing.TB, h http.Handler) request {
	tb.Helper()
	return capture(tb, h, func(c *uitest.Client) { c.Navigate(framePath) })
}

// answerOf returns the body of the handler's answer to q, which must be 200.
func answerOf(tb testing.TB, h http.Handler, q request) []byte {
	tb.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, q.new())
	if w.Code != http.StatusOK {
		tb.Fatalf("%s %s: status %d", q.r.Method, q.r.URL.RequestURI(), w.Code)
	}
	return w.Body.Bytes()
}

// gzipLen returns the size of b compressed at level 6, the usual server's.
func gzipLen(b []byte) int {
	var out bytes.Buffer
	w, _ := gzip.NewWriterLevel(&out, 6)
	w.Write(b)
	w.Close()
	return out.Len()
}

// size is a body's bytes, raw and gzip.
type size struct{ raw, gz int }

func sizeOf(b []byte) size { return size{len(b), gzipLen(b)} }

var regionStart = regexp.MustCompile(`<!--ts& (\w+) page-->`)

// parts is a navigation answer cut into what it is made of: the head (up to
// the body), the page region (its comments included), the embedded signal
// table (the comment with the resource results) and the frame (the rest:
// the layout's body, which a navigation in place carries and the region swap
// does not use).
type parts struct {
	head, frame, region, table int
	embedded                   []byte // the table's r member, the resource results
}

// split cuts a navigation answer.
func split(tb testing.TB, body []byte) parts {
	tb.Helper()
	html := string(body)
	m := regionStart.FindStringSubmatchIndex(html)
	if m == nil {
		tb.Fatal("split: no page region")
	}
	token := html[m[2]:m[3]]
	end := "<!--/ts& " + token + "-->"
	regionEnd := strings.Index(html, end)
	tableStart := strings.Index(html, "<!--ts= "+token+" ")
	body0 := strings.Index(html, "<body>")
	if regionEnd < 0 || tableStart < 0 || body0 < 0 {
		tb.Fatal("split: region end, table or body not found")
	}
	regionEnd += len(end)
	tableEnd := tableStart + strings.Index(html[tableStart:], "-->") + len("-->")
	table := html[tableStart+len("<!--ts= "+token+" ") : tableEnd-len("-->")]
	var t struct {
		R jsontext.Value `json:"r"`
	}
	if err := json.Unmarshal([]byte(table), &t); err != nil {
		tb.Fatalf("split: the signal table: %v", err)
	}
	p := parts{
		head:     body0,
		region:   regionEnd - m[0],
		table:    tableEnd - tableStart,
		embedded: t.R,
	}
	p.frame = len(html) - p.head - p.region - p.table
	return p
}

// discard is a ResponseWriter that keeps nothing but the status.
type discard struct {
	header http.Header
	status int
}

func newDiscard() *discard { return &discard{header: http.Header{}} }

func (d *discard) Header() http.Header { return d.header }

func (d *discard) WriteHeader(status int) {
	if d.status == 0 {
		d.status = status
	}
}

func (d *discard) Write(p []byte) (int, error) {
	d.WriteHeader(http.StatusOK)
	return len(p), nil
}

// Flush satisfies http.Flusher, which the framework looks for.
func (d *discard) Flush() {}

// serveBench returns a benchmark of the handler's answers to q.
func serveBench(h http.Handler, q request) func(b *testing.B) {
	return func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			w := newDiscard()
			h.ServeHTTP(w, q.new())
			if w.status != http.StatusOK {
				b.Fatalf("%s: status %d", q.r.URL.RequestURI(), w.status)
			}
		}
	}
}

// cpu is the best of several runs of a benchmark.
type cpu struct {
	ns, allocs, bytes int64
}

// best runs fn runs times and keeps the run with the fewest ns/op.
func best(tb testing.TB, runs int, fn func(b *testing.B)) cpu {
	tb.Helper()
	var min cpu
	for i := range runs {
		r := testing.Benchmark(fn)
		if r.N == 0 {
			tb.Fatal("a benchmark failed")
		}
		c := cpu{r.NsPerOp(), r.AllocsPerOp(), r.AllocedBytesPerOp()}
		if i == 0 || c.ns < min.ns {
			min = c
		}
	}
	return min
}

// cell writes two numbers as "a / b".
func cell(a, b int) string { return fmt.Sprintf("%d / %d", a, b) }
