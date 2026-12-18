package handlertest_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage"
)

// TestErrorPageOfTheGuard runs the golden tree realerrorpage with the real
// ui: a middleware that answers with ui.ErrorPage shows the error page of
// its own directory, or the nearest above it, inside the layouts above,
// never a layout or error page of a directory below it: not admin's for
// the root's refusal, not that of reports (no middleware) or of the group
// tools for admin's, also on an unknown path. A navigation in place gets
// the page marker.
func TestErrorPageOfTheGuard(t *testing.T) {
	h := realerrorpage.Handler()
	for _, c := range []struct {
		guard, path, body string
	}{
		{"", "/admin/reports", "<root><admin><reports>reports</reports></admin></root>"},
		{"", "/admin/stats", "<root><admin><tools>stats</tools></admin></root>"},
		{"root", "/", "<root>root oops 404</root>"},
		{"root", "/admin/reports", "<root>root oops 404</root>"},
		{"root", "/admin/stats", "<root>root oops 404</root>"},
		{"root", "/admin/nothing", "<root>root oops 404</root>"},
		{"admin", "/admin", "<root><admin>admin oops 404</admin></root>"},
		{"admin", "/admin/reports", "<root><admin>admin oops 404</admin></root>"},
		{"admin", "/admin/stats", "<root><admin>admin oops 404</admin></root>"},
		{"admin", "/admin/nothing", "<root><admin>admin oops 404</admin></root>"},
		{"tools", "/admin/stats", "<root><admin><tools>tools oops 404</tools></admin></root>"},
	} {
		status := 200
		if c.guard != "" {
			status = 404
		}
		for _, nav := range []string{"", "1"} {
			rec := request(h, "GET", c.path, "X-Refuse", c.guard, "X-Templstack-Navigate", nav)
			if body := comments.ReplaceAllString(rec.Body.String(), ""); rec.Code != status || !strings.Contains(body, c.body) || rec.Header().Get("X-Templstack-Page") == "" {
				t.Errorf("%s refusing %s (navigate %q): %d %v\n%s\nwant %d with %s", c.guard, c.path, nav, rec.Code, rec.Header(), body, status, c.body)
			}
		}
	}
}

// comments matches the comments of a render, which mark its page region.
var comments = regexp.MustCompile(`<!--.*?-->`)
