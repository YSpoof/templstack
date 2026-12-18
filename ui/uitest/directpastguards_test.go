package uitest

import (
	"encoding/json/v2"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/ownedup"
)

// asUp returns the stand-in of the fixture ownedup's Guard for the viewer
// name: it puts name where Guard puts its member, and refuses nobody.
func asUp(name string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(ownedup.WithViewer(r.Context(), name)))
		})
	}
}

// hookTo sends the hook word of the form Upload of ownedup with body as the
// runtime does, whatever the answer is.
func hookTo(c *Client, word string, body any) *Answer {
	c.t.Helper()
	payload, _ := json.Marshal(body)
	return c.send(http.MethodPost, "/?_form=ownedup.upload&_upload="+word, link.CallRequest, "application/json", payload)
}

// begin sends the begin hook for the file name of size bytes.
func begin(c *Client, name string, size int) *Answer {
	c.t.Helper()
	return hookTo(c, "begin", map[string]any{"field": "Cover", "name": name, "type": "image/png", "size": size})
}

// tokenOf returns the token of the begin answer a, which must be a 200.
func tokenOf(t *testing.T, a *Answer) string {
	t.Helper()
	var begun begunUpload
	if a.Status != http.StatusOK || json.Unmarshal([]byte(a.Body), &begun) != nil || begun.Token == "" {
		t.Fatalf("begin: %d %q", a.Status, a.Body)
	}
	return begun.Token
}

// The hooks of a direct upload run behind the directory's middleware as a
// page's POST does: the guard answers first for the plain client, whatever
// the hook; past the guards as a viewer who is not the owner the hook's own
// refusal answers, for begin, sign and complete; and as the owner each hook
// answers, the whole upload through Submit included.
func TestDirectHooksPastGuards(t *testing.T) {
	store := startOwnedUp(t)
	c := New(t, ownedup.Handler())
	ann := c.PastGuards(asUp(ownedup.Owner))
	token := tokenOf(t, begin(ann, "a.png", 10))
	complete := map[string]any{"token": token, "tags": []string{"x1", "x2", "x3"}}
	sign := map[string]any{"token": token, "parts": []int{2, 3}}
	abort := map[string]any{"tokens": []string{token}}
	member := New(t, ownedup.Handler())
	member.SetCookie("user", "bob")
	for _, k := range []struct {
		who    string
		client *Client
		want   int
	}{
		{"anonymous", c, http.StatusUnauthorized},
		{"a visitor the guard refuses", member, http.StatusUnauthorized},
		{"past the guards as another viewer", c.PastGuards(asUp("bob")), http.StatusNotFound},
	} {
		for what, a := range map[string]*Answer{
			"begin":    begin(k.client, "b.png", 10),
			"sign":     hookTo(k.client, "sign", sign),
			"complete": hookTo(k.client, "complete", complete),
		} {
			if a.Status != k.want {
				t.Errorf("%s, %s: %d %q, want %d", what, k.who, a.Status, a.Body, k.want)
			}
		}
	}
	if got := ownedup.Seen; len(got.Begun) != 1 || len(got.Signed) != 0 || len(got.Completed) != 0 {
		t.Errorf("a hook ran for a viewer who is not the owner: %+v", got)
	}
	if a := hookTo(ann, "sign", sign); a.Status != http.StatusOK || strings.Count(a.Body, store.URL) != 2 {
		t.Errorf("sign, the owner: %d %q", a.Status, a.Body)
	}
	if a := hookTo(ann, "complete", complete); a.Status != http.StatusOK || !strings.Contains(a.Body, `"stored"`) {
		t.Errorf("complete, the owner: %d %q", a.Status, a.Body)
	}
	for who, client := range map[string]*Client{"anonymous": c, "the owner": ann} {
		if a := hookTo(client, "abort", abort); who == "anonymous" && a.Status != http.StatusUnauthorized || who != "anonymous" && a.Status != http.StatusNoContent {
			t.Errorf("abort, %s: %d %q", who, a.Status, a.Body)
		}
	}
	if got := ownedup.Seen; len(got.Signed) != 1 || len(got.Completed) != 1 || len(got.Aborted) != 1 || !got.Aborted["up-a.png"] {
		t.Errorf("the owner's hooks: %+v", got)
	}
}

// Abort is answered 204 whatever it does, once it ran for each token: past
// the guards as another viewer it runs, sees the viewer who is not the
// owner, and the request is no refusal; the guard still answers first for
// the plain client.
func TestDirectAbortPastGuardsAsAnotherViewer(t *testing.T) {
	startOwnedUp(t)
	c := New(t, ownedup.Handler())
	token := tokenOf(t, begin(c.PastGuards(asUp(ownedup.Owner)), "a.png", 10))
	abort := map[string]any{"tokens": []string{token}}
	if a := hookTo(c, "abort", abort); a.Status != http.StatusUnauthorized || len(ownedup.Seen.Aborted) != 0 {
		t.Errorf("anonymous: %d %q, aborted %v", a.Status, a.Body, ownedup.Seen.Aborted)
	}
	if a := hookTo(c.PastGuards(asUp("bob")), "abort", abort); a.Status != http.StatusNoContent || abortSaw(ownedup.Seen.Aborted, "up-a.png") != "other" {
		t.Errorf("another viewer: %d %q, aborted %v", a.Status, a.Body, ownedup.Seen.Aborted)
	}
}

// abortSaw tells how the abort of ref saw its viewer: "none" when Abort did not
// run for ref, "owner" or "other".
func abortSaw(aborted map[string]bool, ref string) string {
	isOwner, ran := aborted[ref]
	switch {
	case !ran:
		return "none"
	case isOwner:
		return "owner"
	default:
		return "other"
	}
}

// The whole upload through Submit, the hooks of the runtime and the PUTs
// of the parts, runs past the guards as the owner and gives the function
// the file; as another viewer the begin hook's refusal fails the test, and
// for the plain client the guard's.
func TestDirectSubmitPastGuards(t *testing.T) {
	store := startOwnedUp(t)
	c := New(t, ownedup.Handler())
	content := []byte("0123456789")
	a := c.PastGuards(asUp(ownedup.Owner)).Submit("/", ownedup.Upload, url.Values{}, InPlace(), Direct("Cover", "a.png", content))
	if a.Status != http.StatusNoContent || ownedup.Seen.Got != "up-a.png" || string(store.assemble("a.png")) != string(content) {
		t.Fatalf("the owner: %d %q, the function got %q, the store %q", a.Status, a.Body, ownedup.Seen.Got, store.assemble("a.png"))
	}
	if got := ownedup.Seen; len(got.Signed) != 1 || len(got.Completed) != 1 {
		t.Errorf("the owner's hooks: %+v", got)
	}
	for who, client := range map[string]*Client{"another viewer": c.PastGuards(asUp("bob")), "the plain client": c} {
		want := map[string]string{"another viewer": "begin: status 404", "the plain client": "begin: status 401"}[who]
		mustFail(t, func(ft testing.TB) {
			client.With(ft).Submit("/", ownedup.Upload, url.Values{}, InPlace(), Direct("Cover", "b.png", content))
		}, "uitest.Direct", want)
	}
}

// startOwnedUp gives the form of ownedup a store and clears what it saw.
func startOwnedUp(t *testing.T) *testStore {
	t.Helper()
	store := newTestStore(t)
	ownedup.Reset(store.URL)
	return store
}
