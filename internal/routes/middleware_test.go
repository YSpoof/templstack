package routes_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
)

// TestMiddlewareScenarios ties each scenario of the routing spec's
// middleware requirements that the generator decides to the line of the
// middleware tree's handler that implements it.
func TestMiddlewareScenarios(t *testing.T) {
	src := string(generate(t, "testdata/golden/middleware"))
	const pkg = `"` + module + `testdata/golden/middleware`
	for scenario, want := range map[string]string{
		"root middleware first":       `templstackM = templstackui.ChainErrorPages(templstackui.Chain(nil, ` + pkg + `", logRequests), `,
		"directory inside the root":   `templstackM_admin = templstackui.ChainErrorPages(templstackui.Chain(templstackM, ` + pkg + `/admin", templstackr_admin.RequireAdmin), `,
		"directory without its own":   `templstackM_admin__users = templstackui.ChainErrorPages(templstackui.Chain(templstackM_admin, ` + pkg + `/admin/users"), `,
		"package without a function":  `templstackM_admin__jobs = templstackui.ChainErrorPages(templstackui.Chain(templstackM_admin, ` + pkg + `/admin/jobs"), `,
		"imported for its procedures": "\t_ " + pkg + `/admin/jobs"`,
		"page behind its chain":       `templstackPage(templstackMux, "GET /admin", true, templstackui.Behind(templstackM_admin, templstackui.Route(`,
		"bare page keeps middleware":  `templstackPage(templstackMux, "GET /admin/print", true, templstackui.Behind(templstackM_admin, templstackui.Route(`,
		"endpoint inside protection":  `templstackMux.Handle("POST /admin/export", templstackui.RouteProtect(templstackui.Behind(templstackM_admin, http.HandlerFunc(`,
		"safe endpoint behind chain":  `templstackMux.Handle("GET /admin/feed", templstackui.Behind(templstackM_admin, http.HandlerFunc(`,
		"group guarding pages":        `templstackPage(templstackMux, "GET /dashboard", true, templstackui.Behind(templstackM_staff, templstackui.Route(`,
		"value converted in chain":    "templstackPage(templstackMux, \"GET /{team}\", true, templstackui.Behind(templstackM_team, templstackui.Route(func(templstackR *http.Request) templstackc.Component {\n\t\ttemplstackP1, templstackOK := templstackString(",
		"unknown path below admin":    "case len(templstackS) >= 1 && templstackS[0] == \"admin\":\n\t\treturn templstackui.Behind(templstackM_admin, templstackH)",
		"literal before parameter":    "case len(templstackS) >= 1 && templstackS[0] == \"about\":\n\t\treturn templstackui.Behind(templstackM_about, templstackH)",
		"root chain last":             "\treturn templstackui.Behind(templstackM, templstackH)\n}",
		"unknown path dispatched":     "\t\t\ttemplstackMissing(r).ServeHTTP(w, r)",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("%s: no %s in the handler", scenario, want)
		}
	}
	// The group's own level is never selected for an unknown path, and the
	// assets are served before any middleware.
	if strings.Contains(src, `templstackS[0] == "staff"`) {
		t.Error("unknown path beside a group: the group has a case")
	}
	assets, missing := strings.Index(src, "templstackAssets.ServeHTTP"), strings.Index(src, "templstackMissing(r)")
	if assets < 0 || missing < assets {
		t.Error("browser files: not served before the unknown path's middleware")
	}
}

// generateSources generates the handler of a tree given as source files by
// directory, below the module example.com/app.
func generateSources(t *testing.T, rootPkg string, tree map[string]map[string]string) ([]byte, error) {
	t.Helper()
	fset := token.NewFileSet()
	var dirs []routes.Dir
	for rel, files := range tree {
		d := routes.Dir{Rel: rel, ImportPath: strings.TrimSuffix("example.com/app/"+rel, "/"), Package: rootPkg, Root: rel == ""}
		if rel != "" {
			d.Package = rel[strings.LastIndex(rel, "/")+1:]
		}
		for name, src := range files {
			file, err := parser.ParseFile(fset, rel+"/"+name, src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			d.Files = append(d.Files, routes.File{Name: name, Syntax: file})
		}
		dirs = append(dirs, d)
	}
	return routes.Generate(routes.Config{Fset: fset}, dirs)
}

const (
	logMiddleware = "\n\nimport \"net/http\"\n\n//templstack:middleware\nfunc logRequests(next http.Handler) http.Handler { return next }\n"
	homePage      = "\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\nfunc Home() templ.Component { return nil }\n"
)

// TestMiddlewareMain: a root package named main registers its chain as
// main, the name its functions carry at run time.
func TestMiddlewareMain(t *testing.T) {
	src, err := generateSources(t, "main", map[string]map[string]string{
		"": {"app.go": "package main" + logMiddleware, "home.go": "package main" + homePage},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := `templstackM = templstackui.ChainErrorPages(templstackui.Chain(nil, "main", logRequests), nil)`; !strings.Contains(string(src), want) {
		t.Errorf("no %s in the handler:\n%s", want, src)
	}
}

// TestMiddlewareInGroupOnly: when no middleware serves a path that names no
// page, the unknown path is served as without middleware, and the handler
// declares no templstackMissing.
func TestMiddlewareInGroupOnly(t *testing.T) {
	src, err := generateSources(t, "app", map[string]map[string]string{
		"":      {"app.go": "package app" + homePage},
		"staff": {"staff.go": "//templstack:group\npackage staff" + strings.Replace(logMiddleware, "logRequests", "StaffOnly", 1), "dashboard.go": "package staff" + strings.Replace(homePage, "Home", "Dashboard", 1)},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`templstackPage(templstackMux, "GET /dashboard", true, templstackui.Behind(templstackM_staff, templstackui.Route(`,
		`templstackui.RouteNotFound(templstackNotFound).ServeHTTP(w, r)`,
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("no %s in the handler:\n%s", want, src)
		}
	}
	if strings.Contains(string(src), "templstackMissing") {
		t.Errorf("a templstackMissing with nothing to choose:\n%s", src)
	}
}
