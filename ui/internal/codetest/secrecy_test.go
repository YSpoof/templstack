package codetest_test

import (
	"context"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/browser"
	"github.com/yspoof/templstack/ui"
)

// addresses lists every address a visitor can ask the program for: its
// pages, a path that names none, the framework's files, and every code
// module, with the directory of one without middleware of its own.
func addresses(t *testing.T) []string {
	t.Helper()
	list := append(frameworkAddresses(t),
		"/", "/nothing", "/leak/root", "/leak/kit", "/account", "/account/admin", "/account/users",
		"/account/users/leak/account", "/staff", "/staff/leak/staff",
	)
	for _, dir := range []string{"account", "account/users", "account/admin", "staff"} {
		list = append(list, moduleURL(dir))
	}
	return list
}

// frameworkAddresses lists the framework's files a visitor can ask any
// tree for: at their plain path and in the runtime directory, exprs.js and
// pages.js, the service worker and its build module, and the stylesheet.
func frameworkAddresses(t *testing.T) []string {
	t.Helper()
	list := []string{"/_templstack/serviceWorker.js", "/_templstack/serviceWorkerBuild.js"}
	names, err := fs.Glob(browser.Files, "*.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range append(names, "exprs.js", "pages.js") {
		list = append(list, "/_templstack/"+name, runtimeDir()+name)
	}
	var styles strings.Builder
	if err := ui.Styles().Render(ui.NewContext(context.Background()), &styles); err != nil {
		t.Fatal(err)
	}
	href := regexp.MustCompile(`href="([^"]+)"`).FindStringSubmatch(styles.String())
	if href == nil {
		t.Fatalf("no stylesheet: %s", styles.String())
	}
	return append(list, href[1])
}

// Each visitor receives the code of exactly the groups whose chains they
// pass, whatever they ask for: one refused by a chain gets none of its code,
// two sections with different chains give each visitor only their own, and
// the module of a nested group needs the whole chain from the root. Under a
// root whose middleware is marked publiccode the same holds for the guarded
// sections below it, and the code of the root's group is public.
func TestNoCodeBeyondTheChainsPassed(t *testing.T) {
	type visitor struct {
		user   string
		passes []string
	}
	trees := []struct {
		name      string
		h         http.Handler
		list      []string
		constants map[string][]string
		visitors  []visitor
	}{
		{"site", handler, addresses(t), constants, []visitor{
			{"", []string{""}},
			{"bob", []string{"", "account"}},
			{"admin", []string{"", "account", "account/admin"}},
			// RequireUser admits anyone who named themselves.
			{"staff", []string{"", "account", "staff"}},
		}},
		{"open", openH, openAddresses(t), openConstants, []visitor{
			{"", []string{""}},
			{"bob", []string{"", "members"}},
			{"admin", []string{"", "members", "members/admin"}},
			{"staff", []string{"", "members"}},
		}},
	}
	for _, tree := range trees {
		for _, c := range tree.visitors {
			var all strings.Builder
			for _, target := range tree.list {
				all.WriteString(serve(tree.h, http.MethodGet, target, as(c.user)).Body.String())
			}
			holdsOf(t, tree.constants, "everything "+c.user+" can fetch of "+tree.name, all.String(), c.passes...)
		}
	}
}
