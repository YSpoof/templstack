package uitest

import (
	"encoding/json/v2"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/ownedup"
)

// DirectHook sends one hook request of a direct upload and returns its
// answer whatever the status: the guard's for the plain client, the hook's
// refusal past the guards as a viewer who is not the owner, the hook's
// answer as the owner; abort is answered 204.
func TestDirectHook(t *testing.T) {
	store := startOwnedUp(t)
	c := New(t, ownedup.Handler())
	owner, bob := c.PastGuards(asUp(ownedup.Owner)), c.PastGuards(asUp("bob"))
	begun := map[string]any{"field": "Cover", "name": "a.png", "type": "image/png", "size": 10}

	if a := c.DirectHook("/", ownedup.Upload, "begin", begun); a.Status != http.StatusUnauthorized {
		t.Errorf("begin, plain client: %d %q", a.Status, a.Body)
	}
	if a := bob.DirectHook("/", ownedup.Upload, "begin", begun); a.Status != http.StatusNotFound {
		t.Errorf("begin, another viewer: %d %q", a.Status, a.Body)
	}
	a := owner.DirectHook("/", ownedup.Upload, "begin", begun)
	var got begunUpload
	if a.Status != http.StatusOK || json.Unmarshal([]byte(a.Body), &got) != nil || got.Token == "" || got.Parts != 3 {
		t.Fatalf("begin, the owner: %d %q", a.Status, a.Body)
	}

	sign := map[string]any{"token": got.Token, "parts": []int{2, 3}}
	if a := bob.DirectHook("/", ownedup.Upload, "sign", sign); a.Status != http.StatusNotFound {
		t.Errorf("sign, another viewer: %d %q", a.Status, a.Body)
	}
	if a := owner.DirectHook("/", ownedup.Upload, "sign", sign); a.Status != http.StatusOK || strings.Count(a.Body, store.URL) != 2 {
		t.Errorf("sign, the owner: %d %q", a.Status, a.Body)
	}
	complete := map[string]any{"token": got.Token, "tags": []string{"x1", "x2", "x3"}}
	if a := bob.DirectHook("/", ownedup.Upload, "complete", complete); a.Status != http.StatusNotFound {
		t.Errorf("complete, another viewer: %d %q", a.Status, a.Body)
	}
	if a := owner.DirectHook("/", ownedup.Upload, "complete", complete); a.Status != http.StatusOK || !strings.Contains(a.Body, `"stored"`) {
		t.Errorf("complete, the owner: %d %q", a.Status, a.Body)
	}
	abort := map[string]any{"tokens": []string{got.Token}}
	if a := owner.DirectHook("/", ownedup.Upload, "abort", abort); a.Status != http.StatusNoContent || a.Body != "" {
		t.Errorf("abort, the owner: %d %q", a.Status, a.Body)
	}
}

// A hook that is none of begin, sign, complete and abort, a page the client
// cannot reach and a form that is none fail the test.
func TestDirectHookMisuse(t *testing.T) {
	startOwnedUp(t)
	c := New(t, ownedup.Handler())
	mustFail(t, func(ft testing.TB) { c.With(ft).DirectHook("/", ownedup.Upload, "put", nil) }, "uitest.DirectHook", `"put"`)
	mustFail(t, func(ft testing.TB) { c.With(ft).DirectHook("https://elsewhere/", ownedup.Upload, "begin", nil) }, "uitest.DirectHook")
	mustFail(t, func(ft testing.TB) { c.With(ft).DirectHook("/", "no form", "begin", nil) }, "uitest.DirectHook")
}
