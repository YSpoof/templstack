package uitest

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Scenario "Production unchanged": outside development mode a registered
// view changes no byte of the fixture's pages, nor the names of exprs.js
// and pages.js they load, and its module is not served.
func TestViewProductionUnchanged(t *testing.T) {
	c := New(t, fixture.App())
	paths := []string{"/", "/members", "/signin", "/signup", "/steps", "/theme", "/welcome", "/posts?page=1", "/posts/both"}
	pages := func() []string {
		var out []string
		for _, path := range paths {
			a := c.Get(path)
			out = append(out, strings.ReplaceAll(a.Body, render.PageToken(a.Body), "TOKEN"))
		}
		return out
	}
	before := pages()
	source := `[(c0) => (b) => "<p>" + b.esc(c0) + "</p>", ["t"]]`
	gen.RegisterView("github.com/yspoof/templstack/ui/uitest/internal/fixture.PostsBoth", source, "(c0) => {\nreturn [];\n}")
	for i, page := range pages() {
		if page != before[i] {
			t.Errorf("%s changed:\n%s\nbefore:\n%s", paths[i], page, before[i])
		}
	}
	dir := regexp.MustCompile(`/_templstack/runtime-[0-9a-f]+/`).FindString(before[0])
	if dir == "" {
		t.Fatalf("no runtime directory in %s", before[0])
	}
	sum := sha256.Sum256([]byte("import * as $ from \"./expr.js\";\nexport default " + source + ";\n"))
	module := c.Get(dir + "view-" + hex.EncodeToString(sum[:12]) + ".js")
	if module.Status != http.StatusNotFound || module.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("the view's module: %d %v", module.Status, module.Header)
	}
}
