package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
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

// The shape of the rows shard of examples/form_rows, which caps its rows at
// 50: each row's quantity, price and remove handlers capture the keys, the
// amounts and the order form; scenarios "Rows captured by every row" and
// "Failing rows" of add-signal-table.
type tableAmount struct {
	Key             int
	Quantity, Price string
}

var (
	tableOrder = NewForm("uiTableRows.order", func(*Cx, struct{ Customer string }) error { return nil })
	tableRows  = NewShard1("uiTableRows.rows", func(keys rx.Signal[[]int]) templ.Component {
		return tableRowsContent(keys)
	})
)

// tableRowsContent writes a row per key with three handlers each.
func tableRowsContent(keys rx.Signal[[]int]) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		amounts := make([]tableAmount, len(keys.Get()))
		for i, k := range keys.Get() {
			amounts[i] = tableAmount{Key: k, Quantity: "2", Price: "1.50"}
		}
		state := rx.State(ctx, amounts)
		for i, k := range keys.Get() {
			_, _ = io.WriteString(w, `<tr data-templstack-key="`+strconv.Itoa(k)+`">`)
			for _, el := range []string{"input", "input", "button"} {
				_, _ = io.WriteString(w, "<"+el+` name="Items.`+strconv.Itoa(i)+`.X"`)
				if err := templruntime.RenderAttributes(ctx, w, w, el, ref.OnRef(ctx, "input", "0000000a.0", func() {}, keys, state, k, tableOrder)); err != nil {
					return err
				}
				_, _ = io.WriteString(w, ">")
			}
			_, _ = io.WriteString(w, "</tr>")
		}
		return nil
	})
}

// Scenario "Rows captured by every row": 1000 rows answer in less than
// 4 MB and 2 seconds of a processor, with the rows' value once.
func TestTableRowsShard(t *testing.T) {
	keys := make([]string, 1000)
	for i := range keys {
		keys[i] = `"` + strconv.Itoa(i+1) + `"`
	}
	body := `{"instance":"1","args":[[0,"[i]",[` + strings.Join(keys, ",") + `]]],"signals":{}}`
	runtime.LockOSThread() // cpuTime is the thread's
	defer runtime.UnlockOSThread()
	start := cpuTime()
	rw := postShard("uiTableRows.rows", body, nil)
	took := cpuTime() - start
	answer := rw.Body.String()
	if rw.Code != http.StatusOK {
		t.Fatalf("status %d: %.300s", rw.Code, answer)
	}
	if len(answer) >= 4<<20 || took >= 2*time.Second {
		t.Errorf("1000 rows: %d bytes in %v, want under 4 MB and 2 s", len(answer), took)
	}
	if n := strings.Count(answer, `{"Key":"777",`); n != 1 {
		t.Errorf("the rows' value occurs %d times", n)
	}
	if n := strings.Count(answer, `["uiTableRows.order",`); n != 1 {
		t.Errorf("the form's entry occurs %d times", n)
	}
	t.Logf("1000 rows: %d bytes, %v", len(answer), took)
}

// Scenario "Failing rows": a page of 50 rows with an error on every row
// holds the error map once and stays under 300 KB.
func TestTableFailingRows(t *testing.T) {
	errs := map[string]string{}
	keys := make([]int, 50)
	for i := range keys {
		keys[i] = i + 1
		errs["Items."+strconv.Itoa(i)+".Price"] = "must be a positive amount"
	}
	rec := httptest.NewRecorder()
	Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			ctx = render.WithFormOutcome(ctx, &render.FormOutcome{Name: "uiTableRows.order", Errors: errs})
			_, _ = io.WriteString(w, `<!DOCTYPE html><html><head>`)
			if err := Scripts().Render(ctx, w); err != nil {
				return err
			}
			_, _ = io.WriteString(w, `</head><body>`)
			if err := tableRows.Component(rx.State(ctx, keys)).Render(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, `</body></html>`)
			return err
		})
	}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	page := rec.Body.String()
	if rec.Code != http.StatusOK || len(page) >= 300<<10 {
		t.Errorf("status %d, %d bytes, want under 300 KB", rec.Code, len(page))
	}
	if n := strings.Count(page, `"Items.49.Price":"must be a positive amount"`); n != 1 {
		t.Errorf("the error map occurs %d times", n)
	}
	t.Logf("50 failing rows: %d bytes", len(page))
}

// The cause the security audit of examples/form_rows found: a forged shard
// request of 0.9 MiB, 50 amounts of 18 KiB each, captured by three markers
// per row, was answered with 138 MiB. Each value is written once now: the
// answer stays under 2 MiB, linear in the state and the markers.
func TestTableRowsLongTexts(t *testing.T) {
	keys := make([]string, 50)
	amounts := make([]string, 50)
	long := strings.Repeat("9", 18<<10)
	for i := range keys {
		keys[i] = `"` + strconv.Itoa(i+1) + `"`
		amounts[i] = `{"Key":"` + strconv.Itoa(i+1) + `","Quantity":"` + long + `","Price":"1"}`
	}
	body := `{"instance":"1","args":[[0,"[i]",[` + strings.Join(keys, ",") + `]]],` +
		`"signals":{"1:0":["[{Key:i,Quantity:t,Price:t}]",[` + strings.Join(amounts, ",") + `]]}}`
	if len(body) > 1<<20 {
		t.Fatalf("a request of %d bytes is over the shard limit", len(body))
	}
	rw := postShard("uiTableRows.rows", body, nil)
	answer := rw.Body.String()
	if rw.Code != http.StatusOK || len(answer) >= 2<<20 {
		t.Errorf("status %d, %d bytes for a request of %d", rw.Code, len(answer), len(body))
	}
	if n := strings.Count(answer, long); n != 50 {
		t.Errorf("the long texts occur %d times, want each once", n)
	}
}
