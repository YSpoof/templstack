//go:build e2e

package differ

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/differ/testdata/drift"
)

// What a run reads beside the region is read in Chrome: a snapshot of the
// drift tree's home page holds its head region's title (a driver that read
// no element would compare none), and an error thrown in a timer and a
// rejection nothing handles are among what the page threw. In the children
// startServer starts, it serves the tree.
func TestDifferRunReadsHeadAndThrown(t *testing.T) {
	tree := Tree{Name: "drift", Handler: drift.Handler, Pages: Patterns("/stamp", "/{$}")}
	if mode := os.Getenv(serveEnv); mode != "" {
		serve(t, tree, mode)
		return
	}
	sc := scoutTree(t, tree)
	c := startChrome(t, catchScript, 5*time.Minute)
	o := runPage(c, "browser", "/stamp", "/", sc.views["/"])
	switch {
	case o.failure != "" || o.before == nil:
		t.Fatalf("the run failed: %q, region %v, steps %v, errors %v", o.failure, o.before != nil, o.steps, o.errors)
	case !strings.Contains(o.before.Head, "<title>Drift</title>"):
		t.Errorf("the snapshot's head region %q holds no title", o.before.Head)
	case len(o.thrown) != 0:
		t.Errorf("the page threw: %q", o.thrown)
	}

	srv, err := startServer(t, "browser", serverLife)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.stop()
	if !c.open(srv.url + "/") {
		t.Fatal("the runtime was not ready")
	}
	const throwing = `(() => {
  setTimeout(() => {
    throw new Error("thrown in a timer");
  });
  Promise.reject(new Error("nothing handles"));
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 100);
  return promise;
})()`
	var thrown []string
	if err := c.try(throwing, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.try(`differThrown`, &thrown); err != nil {
		t.Fatal(err)
	}
	if all := strings.Join(thrown, "\n"); len(thrown) != 2 || !strings.Contains(all, "Error: thrown in a timer") || !strings.Contains(all, "unhandled rejection: Error: nothing handles") {
		t.Errorf("what the page threw: %q", thrown)
	}
}
