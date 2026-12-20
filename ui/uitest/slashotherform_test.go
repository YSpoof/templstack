package uitest

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/slasherr"
)

// slashQuery is the query every request of the table below carries: the
// redirect keeps it as written.
const slashQuery = "?q=1&r=%2F"

// alikeAnswer reports whether the answers a and b are one: the status, every
// header but Date, and the body, but for what each render of a page draws
// anew (alikeDrawn).
func alikeAnswer(a, b *Answer) bool {
	headers := func(a *Answer) http.Header {
		h := a.Header.Clone()
		h.Del("Date")
		return h
	}
	return a.Status == b.Status && maps.EqualFunc(headers(a), headers(b), slices.Equal) &&
		alikeDrawn.ReplaceAllString(a.Body, "drawn") == alikeDrawn.ReplaceAllString(b.Body, "drawn")
}

// Security: the other form of a page's address (/members for /members/ in
// a tree whose addresses end in a slash) comes behind the page's chain: a
// visitor the guard refuses gets exactly the answer of an address that
// names no page, with the query as sent, not the 308 that would tell the
// page exists; a visitor it admits gets the 308 to the page's form with the
// query kept. A page no guard covers answers 308 to every visitor.
func TestSlashOtherFormComesBehindTheChain(t *testing.T) {
	for _, row := range []struct {
		path, none, to string
		guarded        bool
	}{
		{"/members", "/members/nothing", "/members/", true},
		// The guard exempts its sign-in page by the address as sent, which
		// is the slash form only: the other form is behind it.
		{"/members/login", "/members/nothing", "/members/login/", true},
		{"/pub", "", "/pub/", false},
		{"/items/7", "", "/items/7/", false},
		{"/files/a/b", "", "/files/a/b/", false},
	} {
		for _, v := range slashVisitors {
			c := v.client(t)
			got := c.Get(row.path + slashQuery)
			if row.guarded && v.role != "member" {
				want := c.Get(row.none + slashQuery)
				if got.Status == http.StatusPermanentRedirect || !alikeAnswer(got, want) {
					t.Errorf("%s at %s: %d %v %q\nno page %s: %d %v %q", v.name, row.path, got.Status, got.Header, got.Body, row.none, want.Status, want.Header, want.Body)
				}
				continue
			}
			if got.Status != http.StatusPermanentRedirect || got.Header.Get("Location") != row.to+slashQuery {
				t.Errorf("%s at %s: %d %v, want 308 to %s", v.name, row.path, got.Status, got.Header, row.to+slashQuery)
			}
		}
	}
}

// The same in a tree whose guard answers ui.ErrorPage with 404 (slasherr,
// where X-Refuse names the directory whose guard refuses): the refused
// visitor gets the answer of the path below the page, as a document and as
// the runtime's navigation in place; the admitted visitor gets the 308, as
// a document, and the redirect answer in place, the query kept.
func TestSlashOtherFormComesBehindTheErrorPageGuard(t *testing.T) {
	refused := New(t, slasherr.Handler())
	refused.Header.Set("X-Refuse", "admin")
	admitted := New(t, slasherr.Handler())
	for name, load := range map[string]func(*Client, string) *Answer{
		"document load":       (*Client).Get,
		"navigation in place": (*Client).Navigate,
	} {
		got, want := load(refused, "/admin"+slashQuery), load(refused, "/admin/nothing"+slashQuery)
		if got.Status != http.StatusNotFound || !alikeAnswer(got, want) {
			t.Errorf("refused, %s: %d %v %q\nno page: %d %v %q", name, got.Status, got.Header, got.Body, want.Status, want.Header, want.Body)
		}
	}
	if a := admitted.Get("/admin" + slashQuery); a.Status != http.StatusPermanentRedirect || a.Header.Get("Location") != "/admin/"+slashQuery {
		t.Errorf("admitted, document load: %d %v", a.Status, a.Header)
	}
	if a := admitted.Navigate("/admin" + slashQuery); a.Status != http.StatusNoContent || a.Redirect() != "/admin/"+slashQuery {
		t.Errorf("admitted, navigation in place: %d %v", a.Status, a.Header)
	}
}
