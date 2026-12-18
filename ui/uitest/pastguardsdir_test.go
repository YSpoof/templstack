package uitest

import (
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage"
)

// A stand-in replaces the chain of the directory the page is in; its
// ui.ErrorPage should answer with the error page of that directory (the
// innermost directory with middleware at or above the page), as the real
// guard of that directory does (handlertest TestErrorPageOfTheGuard).
func TestPastGuardsStandInErrorPageOfItsDirectory(t *testing.T) {
	c := New(t, realerrorpage.Handler()).PastGuards(refusing)
	for path, want := range map[string]string{
		"/":              "<root>root oops 404</root>",
		"/admin":         "<root><admin>admin oops 404</admin></root>",
		"/admin/reports": "<root><admin>admin oops 404</admin></root>",
		"/admin/stats":   "<root><admin><tools>tools oops 404</tools></admin></root>",
	} {
		if a := c.Get(path); marks.ReplaceAllString(a.Body, "") != want {
			t.Errorf("%s: %d %q, want %q", path, a.Status, marks.ReplaceAllString(a.Body, ""), want)
		}
	}
}
