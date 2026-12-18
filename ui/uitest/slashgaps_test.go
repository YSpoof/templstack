package uitest

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/slashed/items"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/members"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/pub"
)

// What TestSlashTreeNeverMoreThanTheEndpoint leaves, for every visitor:
// the root page (the pattern /{$}); an address whose parameter does not
// parse, which names no page (the page function, which would answer 404,
// never runs for a data request: its reads are the endpoints' all the
// same, and a view navigation is the 404 page, with no result in it); and
// the page data header on a GET or a HEAD, which is no data request: the
// page, as without it, and no read named in a body runs.
func TestSlashTreeDataGaps(t *testing.T) {
	withPageData(t)
	member := slashVisitors[1].client(t)
	screen := member.Navigate("/pub/")
	for _, v := range slashVisitors {
		c := v.client(t)
		notes, detail := c.Resource(pub.Notes), c.Resource(items.Detail, 7)
		for _, path := range []string{"/", "/items/abc/"} {
			name := v.name + " " + path
			a := c.PageData(path, Read(pub.Notes), Read(items.Detail, 7))
			if a.Status != http.StatusOK || !bytes.Equal(a.Item(0).item, notes.item) || !bytes.Equal(a.Item(1).item, detail.item) {
				t.Errorf("%s: %d %q, the endpoints' %s %s", name, a.Status, a.Body, notes.item, detail.item)
			}
			if a := c.PageData(path, Read(pub.Notes), Read(members.Secret)); a.Status != http.StatusBadRequest || noneOf(a.Body, nil) != "" {
				t.Errorf("%s, the secret: %d %q", name, a.Status, a.Body)
			}
		}
		nav := c.ViewNavigate(screen, "/items/abc/", Read(pub.Notes), Read(items.Detail, 7))
		if nav.Status != http.StatusNotFound || nav.Header.Get("X-Templstack-View") != "" || noneOf(nav.Body, nil) != "" {
			t.Errorf("%s: a view navigation to no page: %d %v\n%s", v.name, nav.Status, nav.Header, nav.Body)
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			send := func(data bool) *Answer {
				r := httptest.NewRequest(method, "/members/", nil)
				if data {
					r.Header.Set("X-Templstack-Data", "1")
					r.Header.Set("X-Templstack-Request", "1")
					r.Header.Set("Content-Type", "application/json")
				}
				return c.Do(r)
			}
			with, without := send(true), send(false)
			if with.Status != without.Status || with.Header.Get("Content-Type") != without.Header.Get("Content-Type") || len(with.Body) != len(without.Body) {
				t.Errorf("%s %s /members/ with the data header: %d %q, without %d %q", v.name, method, with.Status, with.Header.Get("Content-Type"), without.Status, without.Header.Get("Content-Type"))
			}
		}
	}
}
