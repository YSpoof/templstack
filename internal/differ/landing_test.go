package differ

import (
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/internal/differ/testdata/landing"
)

// The scout compares a page that redirects within the site where it lands:
// /moved, whose read redirects to /, starts from another page of /'s frame
// that links to /moved, never from /moved or / itself.
func TestDifferScoutFollowsRedirect(t *testing.T) {
	server := httptest.NewServer(landing.Handler())
	defer server.Close()
	sc, err := newScout(server.URL, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	target, why := sc.target(Page{Pattern: "/moved"})
	if target != "/moved" || why != "" {
		t.Fatalf("target %q, %q", target, why)
	}
	start, linked, why := sc.start(target)
	if why != "" || start == "/moved" || start == "/" || start == "" || !linked {
		t.Errorf("start %q, linked %t, %q", start, linked, why)
	}
	if d := sc.docs["/moved"]; d == nil || d.location != "/" {
		t.Errorf("/moved: %+v", d)
	}
}
