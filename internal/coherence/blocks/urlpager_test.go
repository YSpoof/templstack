package blocks_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// TestURLPagerCoherence renders the URLPager case, a pager whose links
// templ.URL sanitises, with every text and hostile links, on the server
// and its block in the browser, and compares the markup.
func TestURLPagerCoherence(t *testing.T) {
	links := append(slices.Clone(texts), " JaVaScRiPt:alert(1)", "//host/x", "?q=a:b", "a:b/c", "./a:b/c", "\x01javascript:x")
	var plan []region
	for _, s := range links {
		ctx := ui.NewContext(context.Background())
		var b bytes.Buffer
		if err := view.URLPager(s).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		found := regions(t, "URLPager", b.String(), render.From(ctx).Token())
		if len(found) == 0 {
			t.Fatalf("no block in %s", b.String())
		}
		plan = append(plan, found...)
	}
	if !slices.ContainsFunc(plan, func(r region) bool { return strings.Contains(r.Body, "about:invalid#TemplFailedSanitizationURL") }) {
		t.Fatal("no link was refused: the case does not reach templ's sanitiser")
	}
	results := runNode(t, plan)
	for i, r := range plan {
		switch got := results[i]; {
		case got.Error != "":
			t.Errorf("block %s failed in the browser: %s", r.Ref, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("block %s:\nserver  %q\nbrowser %q", r.Ref, normalized(r.Body), normalized(got.HTML))
		}
	}
	t.Logf("%d blocks compared", len(plan))
}
