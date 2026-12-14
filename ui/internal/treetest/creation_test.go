package treetest_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/treetest/lan"
	"github.com/yspoof/templstack/ui/internal/treetest/web"
)

// twoTrees is what the initializer below recovered: code of web and of lan
// on one creating stack, after both trees registered (this package's
// initialization runs after theirs).
var twoTrees any

func init() {
	defer func() { twoTrees = recover() }()
	web.Via(func() { lan.Register("two.trees") })
}

func TestTwoTreesOnOneStack(t *testing.T) {
	msg, _ := twoTrees.(string)
	if !strings.Contains(msg, `"two.trees"`) || !strings.Contains(msg, web.Path) || !strings.Contains(msg, lan.Path) {
		t.Fatalf("recovered %q, want the panic naming two.trees and both trees", twoTrees)
	}
	for name, h := range map[string]http.Handler{"web": webH, "lan": lanH} {
		if rw := call(h, "two.trees", nil); rw.Code != 404 {
			t.Errorf("%s: two.trees: %d, want 404", name, rw.Code)
		}
	}
}

// Real stacks of the Go runtime: what code of lan creates belongs to lan
// only when lan's initializer is on the creating stack.
func TestWhatPackageInitializationMeans(t *testing.T) {
	<-lan.GoroutineDone
	lan.Lazy()
	for name, want := range map[string]int{
		"lan.viaCall":   200, // a package-level var initialized by a call
		"lan.closure":   200, // a closure the initializer calls
		"lan.goroutine": 404, // a goroutine the initializer started
		"lan.lazy":      404, // a sync.OnceValue used after start
	} {
		if rw := call(lanH, name, nil); rw.Code != want {
			t.Errorf("%s: %d, want %d", name, rw.Code, want)
		}
	}
}

// A tree's worker wrapper around another tree's handler: the first request
// that reaches it gets 500, is logged once, and the wrapper then answers 500
// to everything, its build module included.
func TestWorkerOfAnotherTree(t *testing.T) {
	h := web.ServiceWorker(lanH, gen.Worker{})
	start := len(logs.String())
	if rw := get(h, "/p/abc"); rw.Code != 500 {
		t.Errorf("page of lan through web's worker: %d, want 500", rw.Code)
	}
	for _, path := range []string{"/_templstack/serviceWorkerBuild.js", "/_templstack/serviceWorker.js", "/p/abc"} {
		if rw := get(h, path); rw.Code != 500 || strings.Contains(rw.Body.String(), "integrity") {
			t.Errorf("%s after the mistake: %d, want 500", path, rw.Code)
		}
	}
	logged := logs.String()[start:]
	if n := strings.Count(logged, "web.ServiceWorker wraps the Handler() of route tree "+lan.Path+", not that of "+web.Path); n != 1 {
		t.Errorf("%d log lines naming both trees, want 1: %s", n, logged)
	}
	// The wrapper of the right tree is not affected.
	lan.Views["plain"] = func() templ.Component { return templ.Raw("plain") }
	if rw := get(lan.ServiceWorker(lanH, gen.Worker{}), "/t/plain"); rw.Code != 200 {
		t.Errorf("lan's own worker: %d, want 200", rw.Code)
	}
}
