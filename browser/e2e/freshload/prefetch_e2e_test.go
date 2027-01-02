//go:build e2e

package freshload

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
)

// runtimeRequests records the requests of the runtime's navigations that
// reach a handler: "METHOD path", with " prefetch" for one marked
// X-Templstack-Prefetch. Document loads and the framework's own paths are
// left out.
type runtimeRequests struct {
	mu   sync.Mutex
	seen []string
}

func (s *runtimeRequests) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/_templstack/") && (r.Header.Get("X-Templstack-Navigate") != "" || r.Header.Get("X-Templstack-Data") != "") {
			mark := ""
			if r.Header.Get("X-Templstack-Prefetch") == "1" {
				mark = " prefetch"
			}
			s.mu.Lock()
			s.seen = append(s.seen, r.Method+" "+r.URL.Path+mark)
			s.mu.Unlock()
		}
		next.ServeHTTP(w, r)
	})
}

func (s *runtimeRequests) list() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.seen)
}

// mouse sends the mouse event kind at x, y to the tab, as a real pointer.
func (c *tab) mouse(t *testing.T, kind string, x, y float64) {
	t.Helper()
	params := map[string]any{"type": kind, "x": x, "y": y}
	if kind != "mouseMoved" {
		params["button"], params["clickCount"] = "left", 1
	}
	c.b.Call(t, c.session, "Input.dispatchMouseEvent", params)
}

// A page the browser renders from its view (ui.ServerNavigation(false)) is
// fetched ahead as its click asks for it: the pointer resting on a link
// marked hover sends the page data request, marked a prefetch, and no
// page's GET; the click sends nothing more, and the view renders the page.
func TestPrefetchSendsTheViewsRequest(t *testing.T) {
	t.Cleanup(render.SwitchDev(false)) // no development check of the view
	ui.ServerNavigation(false)
	defer ui.ServerNavigation(true)
	resetDraft()
	var requests runtimeRequests
	srv := httptest.NewServer(requests.wrap(Handler()))
	defer srv.Close()
	b := startBrowser(t, 40*time.Second)
	page := b.open(t, "", freshDriver)
	defer page.close(t)
	page.load(t, srv.URL, "/")
	page.waitViews(t)
	var at []float64
	if err := page.evaluate(t, `document.body.setAttribute("data-templstack-preload", "hover");
		const box = document.getElementById("toWizard").getBoundingClientRect();
		[box.x + box.width / 2, box.y + box.height / 2]`, &at); err != nil || len(at) != 2 {
		t.Fatalf("the link: %v %v", at, err)
	}
	page.mouse(t, "mouseMoved", at[0], at[1])
	for start := time.Now(); len(requests.list()) == 0 && time.Since(start) < testscale.Limit(5*time.Second); time.Sleep(25 * time.Millisecond) {
	}
	time.Sleep(200 * time.Millisecond)
	want := []string{"POST /wizard prefetch"}
	if got := requests.list(); !slices.Equal(got, want) {
		t.Fatalf("after the pointer rested on the link the server saw %q, want %q", got, want)
	}
	if err := page.evaluate(t, `globalThis.navigated = Promise.withResolvers(); document.addEventListener("templstack:navigate", (e) => navigated.resolve(e.detail.render), { once: true }); true`, nil); err != nil {
		t.Fatal(err)
	}
	page.mouse(t, "mousePressed", at[0], at[1])
	page.mouse(t, "mouseReleased", at[0], at[1])
	var rendered string
	if err := page.evaluate(t, fmt.Sprintf(`(() => { setTimeout(() => navigated.reject(new Error("no templstack:navigate within %[1]d ms")), %[1]d); return navigated.promise; })()`, testscale.Limit(5*time.Second).Milliseconds()), &rendered); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if got := requests.list(); rendered != "browser" || !slices.Equal(got, want) {
		t.Errorf("the click: rendered by %q, the server saw %q; want the browser's render and %q", rendered, got, want)
	}
	var errors []string
	if err := page.evaluate(t, `freshErrors`, &errors); err != nil || len(errors) > 0 {
		t.Errorf("errors in the page: %q %v", errors, err)
	}
}
