package uitest

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// A procedure and a form declared with ui.TimeLimit(ui.NoLimit).
var (
	limitFree     = ui.NewProc0("uitestLimit.free", func(*ui.Cx) int { return 0 }, ui.Drop, ui.TimeLimit(ui.NoLimit))
	limitFreeForm = ui.NewForm("uitestLimit.form", func(*ui.Cx, struct{ A string }) error { return nil }, ui.TimeLimit(ui.NoLimit))
)

// A page whose table comment names a procedure and a form without a time
// limit is read by the test client: the table is JSON, so the placement of
// a shard resolves from it. The page is built by hand, a derived entry
// whose payload Payload writes and a descriptor Wire writes, through the
// writers' escaping (CommentEscaper) and the reader uitest uses: adding the
// procedure to a fixture page needs the generator.
func TestNoLimitProcedureInTable(t *testing.T) {
	_ = limitFreeForm
	payload, err := render.Payload([]any{limitFree})
	if err != nil {
		t.Fatal(err)
	}
	descriptor, err := json.Marshal(render.DescribeForm("uitestLimit.form").Wire(), json.FormatNilSliceAsNull(true))
	if err != nil {
		t.Fatal(err)
	}
	rc := &render.Context{}
	ctx := render.With(context.Background(), rc)
	start, end := render.ShardComments(ctx, "fixture.results", "1", nil, `[[1],"10"]`)
	table := `<!--ts= ` + rc.Token() + ` ` + render.CommentEscaper.Replace(`{"s":[[1,"t","go"],[2,"=","ab.1",`+payload+`]],"d":[`+string(descriptor)+`]}`) + `-->`
	page := render.PlainRuntimeScriptStart + render.TokenAttribute(ctx) + "></script><body>" + start + "<ul></ul>" + end + table + "</body>"
	p := (&Answer{Status: 200, Header: http.Header{}, Body: page, t: t}).Shard(fixture.Results, 1)
	if p.args != `[[1,"t","go"],"10"]` {
		t.Errorf("placement %s, from the table %s", p.args, table)
	}
}
