package perf

// The server's rendering benchmarks on pages of n rich rows. They run only
// with -bench, under the project's capped script:
//
//	CAP_TIMEOUT=900 scripts/capped.sh nice -n 19 go test -run '^$' \
//		-bench . -benchtime 20x -benchmem ./internal/perf/
//
// TestDumpAnswers (PERFDUMP=label) writes the answers, without what differs
// per render and per build, to compare the bytes of two builds.

import (
	"encoding/json/v2"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/yspoof/templstack/internal/perf/view"
	"github.com/yspoof/templstack/internal/render"
)

var perfSizes = []int{500, 5000}

// answer returns the answer to a GET of path, a navigation when navigate.
func answer(tb testing.TB, path string, navigate bool) []byte {
	r := httptest.NewRequest("GET", path, nil)
	if navigate {
		r.Header.Set("X-Templstack-Navigate", "1")
	}
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, r)
	if w.Code != 200 {
		tb.Fatalf("%s: %d", path, w.Code)
	}
	return w.Body.Bytes()
}

// BenchmarkPage answers navigations to the pages of n rows: plain has no
// binding, rows a handler and a reactive class per row, fat the same
// bindings capturing the whole row.
func BenchmarkPage(b *testing.B) {
	h := Handler()
	for _, page := range []string{"plain", "rows", "fat"} {
		for _, n := range perfSizes {
			b.Run(fmt.Sprintf("%s/%d", page, n), func(b *testing.B) {
				path := fmt.Sprintf("/%s/%d", page, n)
				b.ReportAllocs()
				for b.Loop() {
					r := httptest.NewRequest("GET", path, nil)
					r.Header.Set("X-Templstack-Navigate", "1")
					w := httptest.NewRecorder()
					h.ServeHTTP(w, r)
					if w.Code != 200 {
						b.Fatalf("%s: %d", path, w.Code)
					}
				}
			})
		}
	}
}

// BenchmarkCodec encodes n rows as a payload or a table writes them.
func BenchmarkCodec(b *testing.B) {
	for _, n := range perfSizes {
		v := reflect.ValueOf(view.MakeRows(n))
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				e, err := render.EncodeValue(v)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := json.Marshal(e, json.Deterministic(true)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkPayload writes the payload of one binding capturing an int and
// of one capturing a whole row, without a render context.
func BenchmarkPayload(b *testing.B) {
	row := view.MakeRows(1)[0]
	for _, c := range []struct {
		name     string
		captures []any
	}{{"int", []any{1000}}, {"row", []any{row}}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := render.Payload(c.captures); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkPlaceTable places a table in the bound page of n rows.
func BenchmarkPlaceTable(b *testing.B) {
	for _, n := range perfSizes {
		html := answer(b, fmt.Sprintf("/rows/%d", n), false)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(html)))
			for b.Loop() {
				render.PlaceTable(html, "<!--ts= {}-->")
			}
		})
	}
}

// perRender matches what differs per render and per build: the render's
// token, the build's hash and the head digest that hashes it.
var perRender = regexp.MustCompile(`[A-Z2-7]{20,}|data-templstack-head="[^"]*"|data-templstack-build="[^"]*"|[0-9a-f]{24,}`)

// TestDumpAnswers writes the documents and navigation answers of every page
// under .templstack/perf/LABEL, with perRender blanked.
func TestDumpAnswers(t *testing.T) {
	label := os.Getenv("PERFDUMP")
	if label == "" {
		t.Skip("set PERFDUMP=label")
	}
	dir := filepath.Join("..", "..", ".templstack", "perf", label)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"plain", "rows", "fat"} {
		for _, n := range []int{50, 500} {
			for _, navigate := range []bool{false, true} {
				body := perRender.ReplaceAll(answer(t, fmt.Sprintf("/%s/%d", page, n), navigate), []byte("X"))
				name := fmt.Sprintf("%s_%d_%v.html", page, n, navigate)
				if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
