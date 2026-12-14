package ui_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// gen.RegisterStyles, what styles_templstack.go calls, reaches ui: Styles
// links the stylesheet and Assets serves it.
func TestGenRegisterStyles(t *testing.T) {
	t.Cleanup(ui.ResetStyles(t))
	gen.RegisterStyles("p{color:blue}")
	var b strings.Builder
	if err := ui.Styles().Render(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	href := strings.TrimSuffix(strings.TrimPrefix(b.String(), `<link rel="stylesheet" href="`), `">`)
	rec := httptest.NewRecorder()
	ui.Assets().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, href, nil))
	if rec.Code != 200 || rec.Body.String() != "p{color:blue}" {
		t.Errorf("GET %s: %d %q", href, rec.Code, rec.Body.String())
	}
}
