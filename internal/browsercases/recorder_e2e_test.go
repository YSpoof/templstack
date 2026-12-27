//go:build e2e

package browsercases

import (
	"strings"
	"testing"
)

// The recorder every test's page starts with sees what the page throws in
// a timer and a rejection nothing handles: a test that ends on either
// fails (noErrorsAtTheEnd), so this one empties the record it asked for.
func TestRecorderSeesWhatThePageThrows(t *testing.T) {
	srv := newServer(t)
	c := openPageWith(t, srv.URL+"/", "")
	c.evaluate(`(() => {
  setTimeout(() => {
    throw new Error("thrown in a timer");
  });
  Promise.reject(new Error("nothing handles"));
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 100);
  return promise;
})()`)
	got := c.evaluate(`e2eErrors.join(" | ")`)
	if !strings.Contains(got, "thrown in a timer") || !strings.Contains(got, "unhandled rejection: Error: nothing handles") {
		t.Errorf("the recorder saw %s", got)
	}
	c.evaluate(`(e2eErrors.length = 0, true)`)
}
