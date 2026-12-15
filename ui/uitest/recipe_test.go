package uitest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// The recipes of docs/testing.md that need no helper of their own.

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
