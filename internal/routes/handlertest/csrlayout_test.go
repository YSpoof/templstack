package handlertest_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/handlertest/testdata/csrlayout"
	"github.com/yspoof/templstack/internal/templgen"
)

// csrLayoutRoot is the tree of a csr=false page under a root layout with a
// handler.
const csrLayoutRoot = "testdata/csrlayout"

// TestCSRLayoutTreeIsCurrent keeps the generated files of the tree at
// csrLayoutRoot, a root package alone, equal to what templstack generate
// writes for it (templgen RootPackage, the route handler included);
// UPDATE_GOLDEN=1 rewrites them.
func TestCSRLayoutTreeIsCurrent(t *testing.T) {
	files, _, err := templgen.NewRun().RootPackage(csrLayoutRoot)
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		for name, src := range files {
			if err := os.WriteFile(filepath.Join(csrLayoutRoot, name), src, 0o666); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name, src := range files {
		if got, err := os.ReadFile(filepath.Join(csrLayoutRoot, name)); err != nil || string(got) != string(src) {
			t.Errorf("%s is not what templgen writes (%v); run the test with UPDATE_GOLDEN=1", name, err)
		}
	}
}

// A csr=false page under a root layout with a handler and reactive text:
// the document holds no script element, preload link, head or frame
// attribute, signal table or region comment (docs/pageviews.md "SSR and
// CSR"), but the layout's markers stay as the layout renders them, the
// handler's attribute and the text's comments with the render's token:
// inert, as layouts are not checked (internal/templgen nojs.go). The page
// of the default mode under the same layout loads the runtime that binds
// them.
func TestCSRFalseUnderHandlerLayout(t *testing.T) {
	h := csrlayout.Handler()
	plain := request(h, "GET", "/plain")
	token := regexp.MustCompile(`data-ts-f892d1f4\.0="([A-Z2-7]{26}) `).FindStringSubmatch(plain.Body.String())
	if plain.Code != 200 || token == nil {
		t.Fatalf("GET /plain: %d, no handler marker\n%s", plain.Code, plain.Body)
	}
	want := `<!doctype html><html lang="en"><head><meta charset="utf-8"></head><body>` +
		`<button type="button" data-ts-f892d1f4.0="TOKEN e click [[0]]">Add</button> ` +
		`<output><!--ts$ TOKEN f892d1f4.1 [[0]]-->0<!--/ts$ TOKEN--></output>` +
		`<p>plain</p></body></html>`
	if got := strings.ReplaceAll(plain.Body.String(), token[1], "TOKEN"); got != want {
		t.Errorf("GET /plain:\n%s\nwant\n%s", got, want)
	}
	index := request(h, "GET", "/").Body.String()
	for _, trace := range []string{"<script", "data-templstack-token", "<!--ts= ", "<!--ts& "} {
		if !strings.Contains(index, trace) {
			t.Errorf("GET /: no %q\n%s", trace, index)
		}
	}
}
