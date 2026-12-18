package uitest

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/ownedup"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/items"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/members"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed/pub"
)

// A stream behind a guard: the guard answers the plain client, past the
// guards the function's own check refuses a viewer who is not the owner
// (404, no value), and the owner gets the items.
func TestPastGuardsStream(t *testing.T) {
	c := New(t, ownedup.Handler())
	if a := c.Stream(ownedup.Items); a.Status != http.StatusUnauthorized {
		t.Errorf("anonymous: %d %q", a.Status, a.Body)
	}
	member := New(t, ownedup.Handler())
	member.SetCookie("user", "bob")
	if a := member.Stream(ownedup.Items); a.Status != http.StatusUnauthorized {
		t.Errorf("a visitor the guard refuses: %d %q", a.Status, a.Body)
	}
	if a := c.PastGuards(asUp("bob")).Stream(ownedup.Items); a.Status != http.StatusNotFound {
		t.Errorf("another viewer: %d %q", a.Status, a.Body)
	}
	a := c.PastGuards(asUp(ownedup.Owner)).Stream(ownedup.Items)
	values, failed := Frames[string](a)
	if a.Status != http.StatusOK || failed || strings.Join(values, " ") != "one two three" {
		t.Errorf("the owner: %d %v failed %v %q", a.Status, values, failed, a.Body)
	}
	cut := c.PastGuards(asUp(ownedup.Owner)).StreamFirst(2, ownedup.Items)
	if values, _ := Frames[string](cut); strings.Join(values, " ") != "one two" {
		t.Errorf("the owner, two values: %v", values)
	}
}

// The rule of reads that write stays in force past the guards: a resource
// whose function sets a cookie is a failure (500) at its endpoint for the
// owner as for any visitor, and no cookie reaches the client; the guard
// still answers the plain client first.
func TestPastGuardsReadsDoNotWrite(t *testing.T) {
	c := New(t, ownedup.Handler())
	if a := c.Resource(ownedup.Writer); a.Status != http.StatusUnauthorized {
		t.Errorf("anonymous: %d %q", a.Status, a.Body)
	}
	for _, k := range []struct {
		who    string
		viewer string
		byName bool
	}{
		{"the owner", ownedup.Owner, false},
		{"another viewer", "bob", false},
		{"the owner, by name", ownedup.Owner, true},
	} {
		client := c.PastGuards(asUp(k.viewer))
		a := client.Resource(ownedup.Writer)
		if k.byName {
			a = client.ResourceByName("ownedup.writer")
		}
		if a.Status != http.StatusInternalServerError || strings.Contains(a.Body, "wrote") {
			t.Errorf("%s: %d %q", k.who, a.Status, a.Body)
		}
		if got := a.Header.Values("Set-Cookie"); len(got) != 0 {
			t.Errorf("%s: cookies %v", k.who, got)
		}
	}
}

// A page past the guards places and reads what its own chain holds, no
// more: a page data request or a view navigation of a page outside the
// members' directory that reads a resource the members' guard keeps is
// refused (400, no value) as without PastGuards, whatever the stand-in
// says, while the members' own page reads it past the guards. The check
// sees the chain the request really ran.
func TestPastGuardsPlacementKeepsTheRealChain(t *testing.T) {
	withPageData(t)
	plain := New(t, slashed.Handler())
	past := plain.PastGuards(as("someone"))
	screen := past.Navigate("/pub/")
	for _, path := range []string{"/", "/pub/", "/items/7/"} {
		reads := []PageRead{Read(pub.Notes), Read(members.Secret)}
		for kind, got := range map[string]func(c *Client) *Answer{
			"page data":       func(c *Client) *Answer { return c.PageData(path, reads...) },
			"view navigation": func(c *Client) *Answer { return c.ViewNavigate(screen, path, reads...) },
		} {
			without, with := got(plain), got(past)
			if without.Status != http.StatusBadRequest || with.Status != without.Status || with.Body != without.Body {
				t.Errorf("%s %s: without %d %q, past the guards %d %q", kind, path, without.Status, without.Body, with.Status, with.Body)
			}
			if strings.Contains(with.Body, "secret") {
				t.Errorf("%s %s: the secret travelled past the guards: %q", kind, path, with.Body)
			}
		}
		if a := past.PageData(path, Read(pub.Notes), Read(items.Detail, 7)); a.Status != http.StatusOK {
			t.Errorf("page data %s, reads outside every guard: %d %q", path, a.Status, a.Body)
		}
	}
	if a := plain.PageData("/members/", Read(members.Secret)); a.Status != http.StatusForbidden {
		t.Errorf("the members' page, the plain client: %d %q", a.Status, a.Body)
	}
	if a := past.PageData("/members/", Read(members.Secret)); a.Status != http.StatusOK || Value[string](a.Item(0)) != "the slashed members' secret" {
		t.Errorf("the members' page, past the guards: %d %q", a.Status, a.Body)
	}
}
