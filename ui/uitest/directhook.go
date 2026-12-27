package uitest

import (
	"encoding/json/v2"
	"net/http"
	"slices"

	"github.com/yspoof/templstack/ui/internal/link"
)

// DirectHook sends one request of a direct upload (ui.Direct, as Direct
// runs it) to the form's URL from page, as the runtime does, and returns its
// answer whatever the status: hook is "begin", "sign", "complete" or
// "abort", body the JSON the runtime sends for it (a map or a struct). Use
// it to assert what one hook answers for a viewer it refuses, such as the
// guard's 401 for the plain client or the hook's own refusal past the
// guards (PastGuards); Direct runs the whole upload and fails the test on
// a refusal. Any other hook, or a body that is no JSON, fails the test.
func (c *Client) DirectHook(page string, form any, hook string, body any) *Answer {
	c.t.Helper()
	c.checkPath("uitest.DirectHook", page)
	target, _, err := link.FormTarget(page, form)
	if err != nil {
		c.t.Fatalf("uitest.DirectHook: %v", err)
	}
	if !slices.Contains([]string{"begin", "sign", "complete", "abort"}, hook) {
		c.t.Fatalf("uitest.DirectHook: %q is none of begin, sign, complete and abort", hook)
	}
	payload, err := json.Marshal(body)
	if err != nil {
		c.t.Fatalf("uitest.DirectHook: the body: %v", err)
	}
	return c.sendHook(target, hook, payload)
}

// sendHook sends the hook word of the form at target with payload, its
// JSON body, as the runtime does.
func (c *Client) sendHook(target, word string, payload []byte) *Answer {
	c.t.Helper()
	return c.send(http.MethodPost, target+"&_upload="+word, link.CallRequest, "application/json", payload)
}
