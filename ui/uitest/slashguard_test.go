package uitest

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/items"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/members"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/pub"
)

// slashVisitor is a visitor of the tree slashed: its cookie role, which
// the guard of members admits as member only.
type slashVisitor struct{ name, role string }

// slashVisitors are the visitors of the guard table: no cookie, a member,
// and one signed in with another role.
var slashVisitors = []slashVisitor{{"anonymous", ""}, {"member", "member"}, {"wrong role", "guest"}}

// client returns a client of the tree slashed for v.
func (v slashVisitor) client(t *testing.T) *Client {
	c := New(t, slashed.Handler())
	if v.role != "" {
		c.SetCookie("role", v.role)
	}
	return c
}

// slashPage is a page of the tree slashed at its address with the final
// slash: whether its own chain is the guard's without the exemption
// (guarded), whether it is behind the guard at all, so it may read the
// secret (members), and the reads its view makes.
type slashPage struct {
	path             string
	guarded, members bool
	own              []PageRead
}

// slashPages are the pages of the guard table.
var slashPages = []slashPage{
	{"/pub/", false, false, []PageRead{Read(pub.Notes), Read(items.Detail, 1)}},
	{"/members/", true, true, []PageRead{Read(members.Secret), Read(pub.Notes)}},
	{"/members/login/", false, true, nil},
	{"/items/7/", false, false, []PageRead{Read(items.Detail, 7), Read(items.Where)}},
	{"/files/a/b/", false, false, []PageRead{Read(items.Detail, 2)}},
}

// readsBody returns the body of a page data request with reads, as
// PageData sends it.
func readsBody(t *testing.T, reads []PageRead) string {
	t.Helper()
	body, _, err := pageDataBody(reads)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// slashValues are the texts of the resources' results, none of which an
// answer may hold unless the visitor's endpoint gives it.
var slashValues = []string{"public notes", "members' secret", "detail of item", "resource/slashed.where"}

// noneOf reports the first of slashValues in body but those of allowed.
func noneOf(body string, allowed []string) string {
	for _, v := range slashValues {
		if strings.Contains(body, v) && !strings.Contains(strings.Join(allowed, "\x00"), v) {
			return v
		}
	}
	return ""
}

// A page data request and a view navigation in a tree whose addresses end
// in a slash never give a visitor more than the resource endpoint gives the
// same visitor, at the slash form of each page's address: a read the
// endpoint refuses is refused as the endpoint refuses it, a guarded page's
// data as its endpoint refuses (the guard's 403), a read of a resource
// behind middleware the page did not run is refused (400), and every other
// item equals the endpoint's; a frame document carries the reads sent, as
// the endpoint answers them, and no other result. At the form without the
// slash both get the tree's 308 to the slash form, with no data in it, or
// from a guard that refuses the visitor the answer of a path below it that
// names no page. For
// every visitor (anonymous, member, wrong role), page, set of reads (the
// view's own, each resource alone) and request.
func TestSlashTreeNeverMoreThanTheEndpoint(t *testing.T) {
	withPageData(t)
	sets := [][]PageRead{{Read(pub.Notes)}, {Read(members.Secret)}, {Read(items.Detail, 7)}, {Read(items.Where)}}
	screens := map[string]*Answer{}
	member := slashVisitors[1].client(t)
	for _, p := range slashPages {
		screens[p.path] = member.Navigate(p.path)
	}
	cases := 0
	for _, v := range slashVisitors {
		c := v.client(t)
		secret := c.Resource(members.Secret)
		for _, p := range slashPages {
			for _, reads := range append([][]PageRead{p.own}, sets...) {
				name := fmt.Sprintf("%s %s %s", v.name, p.path, readsBody(t, reads))
				endpoints := make([]*Answer, len(reads))
				var values []string
				for i, read := range reads {
					endpoints[i] = c.Resource(read.resource, read.args...)
					if endpoints[i].Status == http.StatusOK {
						values = append(values, Value[string](endpoints[i]))
					}
				}
				want := expectSlash(p, reads, endpoints, secret)
				data := c.PageData(p.path, reads...)
				checkSlashData(t, "page data "+name, data, want, endpoints, values)
				nav := c.ViewNavigate(screens[p.path], p.path, reads...)
				checkSlashFrame(t, "view navigation "+name, nav, want, values)
				short := strings.TrimSuffix(p.path, "/")
				for kind, pair := range map[string][2]*Answer{
					"page data":       {c.PageData(short, reads...), c.PageData(short+"/nothing", reads...)},
					"view navigation": {c.ViewNavigate(screens[p.path], short, reads...), c.ViewNavigate(screens[p.path], short+"/nothing", reads...)},
				} {
					a, none := pair[0], pair[1]
					redirected := a.Status == http.StatusPermanentRedirect && a.Redirect() == p.path
					if !redirected && (a.Status != none.Status || a.Body != none.Body) || noneOf(a.Body, nil) != "" || a.Header.Get("X-Templstack-View") != "" {
						t.Errorf("%s %s at %s: %d to %q %v\n%s", kind, name, short, a.Status, a.Redirect(), a.Header, a.Body)
					}
				}
				cases += 4
			}
		}
	}
	if want := len(slashVisitors) * len(slashPages) * (1 + len(sets)) * 4; cases != want {
		t.Errorf("%d cases, want %d", cases, want)
	}
}

// slashWant is what the guard table expects of a page data request or a
// view navigation at a slash address: a refusal with its status and body
// ("" for any body), else the reads' items.
type slashWant struct {
	status int
	body   string
}

// expectSlash returns what a request at p with reads must answer, given
// the endpoints' answers to them and to the secret for the same visitor: a
// guarded page refuses as the secret's endpoint does; a read of the secret
// outside members is refused with 400; else the first read the endpoint
// refuses is refused alike; an empty list of reads is refused by the page
// data request (400) and answered by the view navigation (200).
func expectSlash(p slashPage, reads []PageRead, endpoints []*Answer, secret *Answer) slashWant {
	if p.guarded && secret.Status != http.StatusOK {
		return slashWant{secret.Status, secret.Body}
	}
	for _, read := range reads {
		if name, _, _ := render.ResourceOf(read.resource); name == "slashed.secret" && !p.members {
			return slashWant{http.StatusBadRequest, ""}
		}
	}
	for _, e := range endpoints {
		if e.Status != http.StatusOK {
			return slashWant{e.Status, e.Body}
		}
	}
	return slashWant{http.StatusOK, ""}
}

// checkSlashData checks a page data answer a against want: its items
// equal the endpoints' answers byte for byte; it holds no result but
// values.
func checkSlashData(t *testing.T, name string, a *Answer, want slashWant, endpoints []*Answer, values []string) {
	t.Helper()
	if v := noneOf(a.Body, values); v != "" {
		t.Errorf("%s: holds %q: %d\n%s", name, v, a.Status, a.Body)
	}
	switch {
	case len(endpoints) == 0:
		if a.Status != http.StatusBadRequest {
			t.Errorf("%s: no reads: %d %q", name, a.Status, a.Body)
		}
	case want.status != http.StatusOK:
		if a.Status != want.status || want.body != "" && a.Body != want.body {
			t.Errorf("%s: %d %q, want %d %q", name, a.Status, a.Body, want.status, want.body)
		}
	case a.Status != http.StatusOK:
		t.Errorf("%s: %d %q, want 200", name, a.Status, a.Body)
	default:
		for i, e := range endpoints {
			if got := a.Item(i); got.Status != e.Status || !bytes.Equal(got.item, e.item) {
				t.Errorf("%s: item %d %d %s, the endpoint's %d %s", name, i, got.Status, got.item, e.Status, e.item)
			}
		}
	}
}

// checkSlashFrame checks a view navigation's answer a against want: a
// refusal as want says, else the frame document (X-Templstack-View: 1)
// holding every one of values and no other result.
func checkSlashFrame(t *testing.T, name string, a *Answer, want slashWant, values []string) {
	t.Helper()
	if v := noneOf(a.Body, values); v != "" {
		t.Errorf("%s: holds %q: %d\n%s", name, v, a.Status, a.Body)
	}
	if want.status != http.StatusOK {
		if a.Status != want.status || want.body != "" && a.Body != want.body || a.Header.Get("X-Templstack-View") != "" {
			t.Errorf("%s: %d %v %q, want %d %q", name, a.Status, a.Header, a.Body, want.status, want.body)
		}
		return
	}
	if a.Status != http.StatusOK || a.Header.Get("X-Templstack-View") != "1" {
		t.Errorf("%s: %d %v, want the frame document\n%s", name, a.Status, a.Header, a.Body)
		return
	}
	for _, v := range values {
		if !strings.Contains(a.Body, v) {
			t.Errorf("%s: the frame lacks %q\n%s", name, v, a.Body)
		}
	}
}
