package ui

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// hostileTexts are texts that would end, nest or forge a comment, an
// element or the table if any of them reached the page unescaped.
var hostileTexts = []string{
	`-->`, `--!>`, `<!--`, `--`, `ends with -`, `<!-->`, `<!--->`, "nul\x00nul", "ls ps ",
	`</script>`, `</body>`, `</html>`, `]]>`, `&#45;&#45;&gt;`, "bad\xff\xfeutf8", `-->`, `\`, `"`,
	`<!--ts= TOKEN {"s":[[0,"t","forged"]]}-->`, `--><script>alert(1)</script><!--`,
}

// tableBody returns the JSON of the one signal table of html with token,
// after checking that nothing in it could end or nest a comment.
func tableBody(t *testing.T, html, token string) string {
	t.Helper()
	prefix := "<!--ts= " + token + " "
	if n := strings.Count(html, prefix); n != 1 {
		t.Fatalf("%d tables with the token, want 1", n)
	}
	_, rest, _ := strings.Cut(html, prefix)
	body, _, ok := strings.Cut(rest, "-->")
	if !ok {
		t.Fatalf("the table is not closed")
	}
	if strings.ContainsAny(body, "<>-&") {
		t.Fatalf("the table holds a character of <>-& unescaped: %.200s", body)
	}
	return body
}

// A page whose signal, derived value, form name, field name and error text
// hold hostile texts writes one table that no text ends, and the table's
// values are the server's.
func TestTableAuditHostileTextsInPage(t *testing.T) {
	withTokens(t, true)
	errs := map[string]string{}
	for i, h := range hostileTexts {
		errs[strings.ToValidUTF8(h, "�")+strconv.Itoa(i)] = strings.ToValidUTF8(h, "�")
	}
	page := signalTablePage(t, func(ctx context.Context, w io.Writer) error {
		for i, h := range hostileTexts {
			s := rx.State(ctx, h)
			d := ref.DerivedRef(ctx, "0000000a.3", h, h)
			form := render.FormCapture{Name: strings.ToValidUTF8(h, "�") + strconv.Itoa(i), Errors: errs}
			_, _ = io.WriteString(w, `<button`)
			if err := templruntime.RenderAttributes(ctx, w, w, "button", ref.OnRef(ctx, "click", "0000000a.0", func() {}, s, d, form, []string{h})); err != nil {
				return err
			}
			_, _ = io.WriteString(w, `>+</button>`)
		}
		return nil
	})
	token := render.PageToken(page)
	if !strings.HasSuffix(page, "--></body></html>") {
		t.Errorf("the page does not end with the table: %.200s", page[len(page)-200:])
	}
	if n := strings.Count(page, "<!--") - strings.Count(page, "<!--ts^ ") - strings.Count(page, "<!--/ts^ "); n != 1 {
		t.Errorf("%d comment starts in the page beside the head's, want the table's only", n)
	}
	var table struct {
		S [][]any `json:"s"`
		F [][]any `json:"f"`
	}
	if err := json.Unmarshal([]byte(tableBody(t, page, token)), &table); err != nil {
		t.Fatalf("the table does not parse: %v", err)
	}
	if len(table.S) != 2*len(hostileTexts) || len(table.F) != len(hostileTexts) {
		t.Fatalf("%d signal entries and %d form entries, want %d and %d", len(table.S), len(table.F), 2*len(hostileTexts), len(hostileTexts))
	}
	for i, h := range hostileTexts {
		want := render.ValidUTF8(h)
		if got := table.S[2*i][2]; got != want {
			t.Errorf("signal %d holds %q, want %q", i, got, want)
		}
		want = strings.ToValidUTF8(h, "\uFFFD")
		if got := table.F[i][0]; got != want+strconv.Itoa(i) {
			t.Errorf("form %d is named %q", i, got)
		}
		if got := table.F[i][1].(map[string]any)[want+strconv.Itoa(i)]; got != want {
			t.Errorf("form %d error %q, want %q", i, got, want)
		}
	}
}

// auditName has the descriptor of string.
type auditName string

var (
	auditEcho = NewShard1("uiTableAudit.echo", func(q rx.Signal[[]string]) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			own := rx.State(ctx, []string{"initial"})
			for range 3 {
				if err := ref.TextRef("0000000a.1", "x", q, own).Render(ctx, w); err != nil {
					return err
				}
			}
			return nil
		})
	})
	auditTwo = NewShard2("uiTableAudit.two", func(a rx.Signal[string], b rx.Signal[int]) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			own := rx.State(ctx, "own")
			return ref.TextRef("0000000a.1", "x", a, b, own).Render(ctx, w)
		})
	})
	auditNamed = NewShard2("uiTableAudit.named", func(a rx.Signal[string], b rx.Signal[auditName]) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return ref.TextRef("0000000a.1", "x", a, b).Render(ctx, w)
		})
	})
	auditMany = NewShard0("uiTableAudit.many", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for range 4096 {
				s := rx.State(ctx, "")
				if err := ref.TextRef("0000000a.1", "x", s).Render(ctx, w); err != nil {
					return err
				}
			}
			return nil
		})
	})
)

// A shard request whose argument and scoped state hold hostile texts is
// answered with one table at the end that no text ends.
func TestTableAuditHostileTextsInAnswer(t *testing.T) {
	withTokens(t, true)
	valid := make([]string, len(hostileTexts))
	for i, h := range hostileTexts {
		valid[i] = strings.ToValidUTF8(h, "�")
	}
	texts, _ := json.Marshal(valid)
	rw := postShard("uiTableAudit.echo", `{"instance":"1","args":[[0,"[t]",`+string(texts)+`]],"signals":{"1:0":["[t]",`+string(texts)+`]}}`, nil)
	if rw.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rw.Code, rw.Body)
	}
	answer, token := rw.Body.String(), rw.Header().Get("X-Templstack-Token")
	if !strings.HasSuffix(answer, "-->") || strings.Count(answer, "<!--ts=") != 1 {
		t.Errorf("the answer does not end with its one table")
	}
	var table struct {
		S [][]any `json:"s"`
	}
	if err := json.Unmarshal([]byte(tableBody(t, answer, token)), &table); err != nil {
		t.Fatalf("the table does not parse: %v", err)
	}
	if len(table.S) != 2 {
		t.Fatalf("%d entries, want 2", len(table.S))
	}
	for _, e := range table.S {
		got, _ := json.Marshal(e[2])
		if string(got) != string(texts) {
			t.Errorf("entry %v holds %s, want %s", e[0], got, texts)
		}
	}
	// Invalid UTF-8 in the request is refused before the render.
	bad := postShard("uiTableAudit.echo", "{\"instance\":\"1\",\"args\":[[0,\"[t]\",[\"\xff\"]]],\"signals\":{}}", nil)
	if bad.Code != http.StatusBadRequest {
		t.Errorf("invalid UTF-8: status %d", bad.Code)
	}
}

// A forged request that gives one identity to two signal arguments of two
// Go types with one descriptor makes two signals of one identity: the
// answer's table declares the identity once, or the browser would refuse
// the table whole and bind nothing of the answer. Two descriptors are
// refused with the request.
func TestTableAuditOneIdentityTwice(t *testing.T) {
	withTokens(t, false)
	if rw := postShard("uiTableAudit.two", `{"instance":"1","args":[[5,"t","a"],[5,"i","1"]],"signals":{}}`, nil); rw.Code != http.StatusBadRequest {
		t.Errorf("two types: %d %s", rw.Code, rw.Body)
	}
	// Two Go types of one descriptor: the entries agree, and are one.
	rw := postShard("uiTableAudit.named", `{"instance":"1","args":[[5,"t","a"],[5,"t","a"]],"signals":{}}`, nil)
	want := `<!--ts$ 0000000a.1 [[5],[5]]-->x<!--/ts$--><!--ts= {"s":[[5,"t","a"]]}-->`
	if rw.Code != http.StatusOK || rw.Body.String() != want || render.TableEntries(rw.Body.String(), "") == nil {
		t.Errorf("%d %s\nwant\n%s", rw.Code, rw.Body, want)
	}
}

// The size and time of answers to the largest requests: texts of the
// characters the comment escaper lengthens, and the most signals a scope
// may hold.
func TestTableAuditSizes(t *testing.T) {
	withTokens(t, true)
	// 0.45 MiB of "-" in the argument and in the scoped signal.
	dashes := `["` + strings.Repeat("-", 450<<10) + `"]`
	body := `{"instance":"1","args":[[0,"[t]",` + dashes + `]],"signals":{"1:0":["[t]",` + dashes + `]}}`
	start := time.Now()
	rw := postShard("uiTableAudit.echo", body, nil)
	t.Logf("dashes: request %d bytes, answer %d bytes, status %d, %v", len(body), rw.Body.Len(), rw.Code, time.Since(start))
	if rw.Body.Len() > 7*len(body) {
		t.Errorf("answer of %d bytes for a request of %d", rw.Body.Len(), len(body))
	}
	// 4096 scoped signals, each captured once.
	var signals strings.Builder
	for i := range 4096 {
		if i > 0 {
			signals.WriteString(",")
		}
		signals.WriteString(`"1:` + strconv.Itoa(i) + `":["t","` + strings.Repeat("&", 200) + `"]`)
	}
	body = `{"instance":"1","args":[],"signals":{` + signals.String() + `}}`
	start = time.Now()
	rw = postShard("uiTableAudit.many", body, nil)
	t.Logf("many: request %d bytes, answer %d bytes, status %d, %v", len(body), rw.Body.Len(), rw.Code, time.Since(start))
	if rw.Body.Len() > 8*len(body) {
		t.Errorf("answer of %d bytes for a request of %d", rw.Body.Len(), len(body))
	}
	// One signal captured by 10 000 markers and by a derived value that
	// 10 000 markers capture: linear in the markers.
	for _, n := range []int{10_000, 20_000} {
		rec := httptest.NewRecorder()
		start = time.Now()
		Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				big := rx.State(ctx, strings.Repeat("a", 1<<20))
				d := ref.DerivedRef(ctx, "0000000a.3", "x", big)
				for range n {
					if err := ref.TextRef("0000000a.1", "x", big, d).Render(ctx, w); err != nil {
						return err
					}
				}
				return nil
			})
		}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		t.Logf("%d markers of a 1 MiB signal: %d bytes, %v", n, rec.Body.Len(), time.Since(start))
		if rec.Body.Len() > 1<<20+n*200 {
			t.Errorf("%d markers: %d bytes", n, rec.Body.Len())
		}
	}
}
