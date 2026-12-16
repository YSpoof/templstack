package codetest_test

import (
	"context"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/browser"
	"github.com/yspoof/templstack/ui"
)

// addresses lists every address a visitor can ask the program for: its
// pages, a path that names none, the framework's files at their plain path
// and in the runtime directory, exprs.js and pages.js, the service worker and
// its build module, the stylesheet, and every code module, with the
// directory of one without middleware of its own.
func addresses(t *testing.T) []string {
	t.Helper()
	list := []string{
		"/", "/nothing", "/leak/root", "/leak/kit", "/account", "/account/admin", "/account/users",
		"/account/users/leak/account", "/staff", "/staff/leak/staff",
		"/_templstack/serviceWorker.js", "/_templstack/serviceWorkerBuild.js",
	}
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
	list = append(list, href[1])
	for _, dir := range []string{"account", "account/users", "account/admin", "staff"} {
		list = append(list, moduleURL(dir))
	}
	return list
}

// Each visitor receives the code of exactly the groups whose chains they
// pass, whatever they ask for: one refused by a chain gets none of its code,
// two sections with different chains give each visitor only their own, and
// the module of a nested group needs the whole chain from the root.
func TestNoCodeBeyondTheChainsPassed(t *testing.T) {
	list := addresses(t)
	for _, c := range []struct {
		user   string
		passes []string
	}{
		{"", []string{""}},
		{"bob", []string{"", "account"}},
		{"admin", []string{"", "account", "account/admin"}},
		// RequireUser admits anyone who named themselves.
		{"staff", []string{"", "account", "staff"}},
	} {
		var all strings.Builder
		for _, target := range list {
			all.WriteString(get(target, as(c.user)).Body.String())
		}
		holds(t, "everything "+c.user+" can fetch", all.String(), c.passes...)
	}
}
