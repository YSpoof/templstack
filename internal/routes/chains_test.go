package routes_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Chains lists each page and each error page, each with the
// layouts around it, outermost first: nested directories add theirs, a
// layout marked root keeps only the root's above it, a page marked bare
// has none.
func TestChains(t *testing.T) {
	const failed = templImport + "//templstack:error\nfunc Failed(status int) templ.Component { return nil }\n"
	layout := func(pkg, words string) string {
		return "package " + pkg + templImport + "//templstack:layout" + words + "\nfunc Layout() templ.Component { return nil }\n"
	}
	page := func(pkg, name, words string) string {
		return "package " + pkg + templImport + "//templstack:page" + words + "\nfunc " + name + "() templ.Component { return nil }\n"
	}
	out, err := generateTreeOutput(t, map[string]map[string]string{
		"": {"app.go": layout("app", ""), "home.go": page("app", "Home", ""), "failed.go": "package app" + failed,
			"solo.go": page("app", "Solo", " bare")},
		"admin":      {"layout.go": layout("admin", ""), "dash.go": page("admin", "Dash", " ssr=false"), "failed.go": "package admin" + failed},
		"admin/deep": {"layout.go": layout("deep", " root"), "deep.go": page("deep", "Deep", " csr=false")},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range out.Chains() {
		got = append(got, fmt.Sprintf("%s %s", strings.TrimPrefix(c.Component, "example.com/"), strings.ReplaceAll(strings.Join(c.Layouts, " "), "example.com/", "")))
	}
	slices.Sort(got)
	want := []string{
		"app.Failed app.Layout",
		"app.Home app.Layout",
		"app.Solo ",
		"app/admin.Dash app.Layout app/admin.Layout",
		"app/admin.Failed app.Layout app/admin.Layout",
		"app/admin/deep.Deep app.Layout app/admin/deep.Layout",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
