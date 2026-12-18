package blocks_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// TestFilesCoherence renders the blocks that name files of sets on the
// server and in the browser's builder, with the expression tables as the
// server serves them in exprs.js, which carries the addresses of the files
// they name: the markup is the same byte for byte, the addresses the
// server's URL gives, through the attribute writer's URL rules.
func TestFilesCoherence(t *testing.T) {
	var plan []region
	for _, s := range []string{"", "a", `"><script>`, "x"} {
		ctx := ui.NewContext(context.Background())
		var b bytes.Buffer
		if err := view.Files(s).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		found := regions(t, "Files", b.String(), render.From(ctx).Token())
		if len(found) == 0 {
			t.Fatalf("no block in %s", b.String())
		}
		plan = append(plan, found...)
	}
	if !strings.Contains(plan[0].Body, "/static/") || !strings.Contains(plan[0].Body, "/kitfiles/") || !strings.Contains(plan[0].Body, "%C3%BC/x&amp;y.svg") {
		t.Fatalf("the server's addresses: %s", plan[0].Body)
	}
	results := runNodeTable(t, plan, servedTables(t))
	for i, r := range plan {
		switch got := results[i]; {
		case got.Error != "":
			t.Errorf("block %s failed in the browser: %s", r.Ref, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("block %s:\nserver  %q\nbrowser %q", r.Ref, normalized(r.Body), normalized(got.HTML))
		}
	}
}

// servedTables returns the default export of exprs.js as the framework's
// handler serves it.
func servedTables(t *testing.T) string {
	t.Helper()
	w := httptest.NewRecorder()
	ui.Assets().ServeHTTP(w, httptest.NewRequest(http.MethodGet, ui.AssetsPath+"exprs.js", nil))
	body, ok := strings.CutPrefix(w.Body.String(), "import * as $ from \"./expr.js\";\n")
	for ok && strings.HasPrefix(body, "import \"./") {
		_, body, ok = strings.Cut(body, "\n")
	}
	body, ok = strings.CutPrefix(body, "export default ")
	if !ok || !strings.Contains(body, "$.files({") {
		t.Fatalf("exprs.js: %.300s", w.Body.String())
	}
	return strings.TrimSuffix(body, ";\n")
}
