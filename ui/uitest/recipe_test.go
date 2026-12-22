package uitest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// The recipes of docs/testing.md and docs/testingfeatures.md that need no helper of their own.

// Recipe "A shard requested signed out": the placement a signed-in client
// took is refreshed by a client without the session, which reads the
// refusal's status.
func TestRecipeShardSignedOut(t *testing.T) {
	inModes(t, func(t *testing.T) {
		member := New(t, fixture.App())
		if !Value[bool](member.Call(fixture.SignIn, "ana", "secret")) {
			t.Fatal("sign-in refused")
		}
		placement := member.Get("/members").Shard(fixture.Secret, 1)
		if a := member.Refresh(placement); a.Status != http.StatusOK || a.Clean() != `<p class="secret">ana</p>` {
			t.Errorf("signed in: %d %q", a.Status, a.Clean())
		}
		if a := New(t, fixture.App()).Refresh(placement); a.Status != http.StatusUnauthorized || strings.Contains(a.Body, "ana") {
			t.Errorf("signed out: %d %q", a.Status, a.Body)
		}
	})
}

// Recipe "A cookie of the application's own name": a Cookie in the
// client's Header goes beside the jar's cookies, with every helper and
// with Do; a Cookie of the request given to Do replaces them.
func TestRecipeOwnCookie(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) {
		t.Fatal("sign-in refused")
	}
	c.Header.Set("Cookie", "sid=legacy")
	beside := func(what string, a *Answer) {
		t.Helper()
		got := s.last().Header.Values("Cookie")
		if a.Status != http.StatusOK || len(got) != 1 || !strings.HasPrefix(got[0], "sid=legacy; __Host-session=") {
			t.Errorf("%s: %d %q", what, a.Status, got)
		}
	}
	beside("Get", c.Get("/members"))
	beside("Do", c.Do(httptest.NewRequest(http.MethodGet, "/members", nil)))
	r := httptest.NewRequest(http.MethodGet, "/members", nil)
	r.Header.Set("Cookie", "sid=other")
	if a := c.Do(r); a.Status != http.StatusSeeOther || s.last().Header.Get("Cookie") != "sid=other" {
		t.Errorf("Do with its own Cookie: %d %q", a.Status, s.last().Header.Get("Cookie"))
	}
}

// Recipe "A hostile request" (docs/testing.md, "Any other request"): Do
// sends what no helper sends, a call and a form's submission from another
// site or origin, with the visitor's cookies, and the handler refuses each
// before its function runs; the same request from the page's own origin
// passes, so the refusal is the origin's.
func TestRecipeHostileRequest(t *testing.T) {
	inModes(t, func(t *testing.T) {
		c := New(t, fixture.App())
		if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) {
			t.Fatal("sign-in refused")
		}
		for _, test := range []struct {
			name, site, origin string
			want               int
		}{
			{"the page's origin", "same-origin", "https://localhost", 0},
			{"another site", "cross-site", "https://evil.example", http.StatusForbidden},
			{"another origin of the site", "same-site", "https://evil.localhost", http.StatusForbidden},
			{"another origin, an old browser", "", "https://evil.example", http.StatusForbidden},
			{"an opaque origin", "", "null", http.StatusForbidden},
		} {
			forged := func(r *http.Request) *Answer {
				if test.site != "" {
					r.Header.Set("Sec-Fetch-Site", test.site)
				}
				r.Header.Set("Origin", test.origin)
				return c.Do(r)
			}
			call := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.greet", strings.NewReader(`["Ada"]`))
			call.Header.Set("Content-Type", "application/json")
			call.Header.Set("X-Templstack-Request", "1")
			if a, want := forged(call), max(test.want, http.StatusOK); a.Status != want || (want != http.StatusOK && strings.Contains(a.Body, "Ada")) {
				t.Errorf("a call from %s: %d %q, want %d", test.name, a.Status, a.Body, want)
			}
			form := httptest.NewRequest(http.MethodPost, "/signup?_form=fixture.signUp", strings.NewReader("Name=mallory&Age=42"))
			form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if a, want := forged(form), max(test.want, http.StatusSeeOther); a.Status != want || (want != http.StatusSeeOther && a.Redirect() != "") {
				t.Errorf("a submission from %s: %d %q, want %d", test.name, a.Status, a.Redirect(), want)
			}
		}
	})
}
