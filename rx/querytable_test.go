package rx_test

import (
	"context"
	"encoding/json/v2"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// A render key's value, and a State seeded from it that a marker captures,
// are written in the page's signal table, whatever the visitor put in the
// address: the table stays one comment (no "-", "<", ">" or "&" inside it)
// and each value reads back as sent (docs/security.md, "What reaches the
// browser").
func TestRenderKeyHostileValueInTheTable(t *testing.T) {
	for _, v := range []string{"--><script>alert(1)</script>", "--!>", "<!--", "<!-->", "</script>", "a&amp;b", "\u2028\u2029", "\x00\x01\x1f\x7f", "\r\n", `"\`} {
		rc := &irender.Context{Request: httptest.NewRequest("GET", "/?q="+url.QueryEscape(v), nil)}
		rc.KeepTable()
		ctx := irender.With(context.Background(), rc)
		q := ref.RenderKey(rx.Query(ctx, "q", ""))
		seeded := rx.State(ctx, q.Get()+"!")
		ref.AttrRef(ctx, "title", "00000a5e.0", "x", seeded)
		table := rc.SignalTable()
		start := strings.Index(table, "{")
		body, closed := strings.CutSuffix(table, "-->")
		if !strings.HasPrefix(table, "<!--ts= ") || start < 0 || !closed || strings.ContainsAny(body[start:], "-<>&") {
			t.Errorf("%q: the table is not one comment: %s", v, table)
			continue
		}
		var members struct {
			S [][]any `json:"s"`
		}
		if err := json.Unmarshal([]byte(body[start:]), &members); err != nil {
			t.Errorf("%q: %v in %s", v, err, table)
			continue
		}
		var got []any
		for _, e := range members.S {
			got = append(got, e[2])
		}
		if len(got) != 2 || got[0] != v+"!" || got[1] != v {
			t.Errorf("%q: the table holds %q", v, got)
		}
	}
}
