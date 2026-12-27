package routes_test

import (
	"testing"

	"github.com/yspoof/templstack/internal/routes"
)

// TestUnderBySegments: a package is below a directory by whole path
// segments: administrator is not below admin.
func TestUnderBySegments(t *testing.T) {
	for _, c := range []struct {
		pkg, dir string
		want     bool
	}{
		{"m/admin", "m/admin", true},
		{"m/admin/users", "m/admin", true},
		{"m/administrator", "m/admin", false},
		{"m/admin-x/users", "m/admin", false},
		{"m/admin", "m/admin/users", false},
		{"m", "m/admin", false},
		{"M/admin", "m/admin", false},
	} {
		if got := routes.Under(c.pkg, c.dir); got != c.want {
			t.Errorf("Under(%q, %q) = %v, want %v", c.pkg, c.dir, got, c.want)
		}
	}
}

// TestCodeGuardBySegments: the middleware that guards a package's code is
// that of the innermost directory at or above it, by path segments, that is
// not marked publiccode: administrator beside the guarded admin has none,
// a package below a directory of the tree that the tree was not given has
// that directory's, and a package outside the tree does not belong to it.
func TestCodeGuardBySegments(t *testing.T) {
	const guard = "\n\nimport \"net/http\"\n\n//templstack:middleware\nfunc Guard(next http.Handler) http.Handler { return next }\n"
	page := func(pkg string) string {
		return "package " + pkg + templImport + "//templstack:page\nfunc Page() templ.Component { return nil }\n"
	}
	out, err := generateTreeOutput(t, map[string]map[string]string{
		"":              {"app.go": hostileHome, "log.go": "package app" + "\n\nimport \"net/http\"\n\n//templstack:middleware publiccode\nfunc logRequests(next http.Handler) http.Handler { return next }\n"},
		"admin":         {"guard.go": "package admin" + guard, "index.go": page("admin")},
		"admin/users":   {"index.go": page("users")},
		"administrator": {"index.go": page("administrator")},
	})
	if err != nil {
		t.Fatal(err)
	}
	const app = "example.com/app"
	for _, c := range []struct {
		pkg, served, guard string
		ok                 bool
	}{
		{app, app, "", true},
		{app + "/admin", app + "/admin", app + "/admin", true},
		{app + "/admin/users", app + "/admin/users", app + "/admin", true},
		{app + "/administrator", app + "/administrator", "", true},
		// A package below a directory of the tree that the tree was not
		// given (a directory its walk skips, a file of another system) is
		// served by the nearest directory above it, as at run time.
		{app + "/admin/Users", app + "/admin", app + "/admin", true},
		{app + "/admin/_parts", app + "/admin", app + "/admin", true},
		{app + "/admin/users/testdata/kit", app + "/admin/users", app + "/admin", true},
		{app + "/administrator/_parts", app + "/administrator", "", true},
		{app + "/_parts", app, "", true},
		{"example.com/application", "", "", false},
		{"example.com/other", "", "", false},
	} {
		served, guard, ok := out.CodeGuard(c.pkg)
		if served != c.served || guard != c.guard || ok != c.ok {
			t.Errorf("CodeGuard(%q) = %q, %q, %v; want %q, %q, %v", c.pkg, served, guard, ok, c.served, c.guard, c.ok)
		}
	}
}
