package routes_test

import (
	"strings"
	"testing"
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
		"protection inside the chain": `templstackMux.Handle("POST /admin/export", templstackui.Behind(templstackM_admin, templstackui.RouteProtect(http.HandlerFunc(`,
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

const (
	logMiddleware = "\n\nimport \"net/http\"\n\n//templstack:middleware\nfunc logRequests(next http.Handler) http.Handler { return next }\n"
	homePage      = "\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\nfunc Home() templ.Component { return nil }\n"
)

// TestMiddlewareMain: a root package named main registers its chain as
// main, the name its functions carry at run time.
func TestMiddlewareMain(t *testing.T) {
	out, err := generateTreeOutput(t, map[string]map[string]string{
		"": {"app.go": "package main" + logMiddleware, "home.go": "package main" + homePage},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := out.Source
	if want := `templstackM = templstackui.ChainErrorPages(templstackui.Chain(nil, "main", logRequests), nil)`; !strings.Contains(string(src), want) {
		t.Errorf("no %s in the handler:\n%s", want, src)
	}
}

// TestMiddlewareInGroupOnly: when no middleware serves a path that names no
// page, the unknown path is served as without middleware, and the handler
// declares no templstackMissing.
func TestMiddlewareInGroupOnly(t *testing.T) {
	out, err := generateTreeOutput(t, map[string]map[string]string{
		"":      {"app.go": "package app" + homePage},
		"staff": {"staff.go": "//templstack:group\npackage staff" + strings.Replace(logMiddleware, "logRequests", "StaffOnly", 1), "dashboard.go": "package staff" + strings.Replace(homePage, "Home", "Dashboard", 1)},
	})
	if err != nil {
		t.Fatal(err)
	}
	src := out.Source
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

// TestMiddlewareMarkWithSpace: a middleware mark written with white space
// after the slashes or around the colon is a comment, so the directory would
// be served behind no middleware and nothing would say so: it is an error.
// So is one below a blank line, above a variable, in a block comment, or
// with one word that is not publiccode. White space after //templstack: is
// an error for every mark: gofmt takes such a line for a comment and
// rewrites it as one. Prose that starts with the same words is no mark.
func TestMiddlewareMarkWithSpace(t *testing.T) {
	const page = "package admin\n\nimport \"github.com/a-h/templ\"\n\n//templstack:page\nfunc Index() templ.Component { return nil }\n"
	guard := func(comment string) string {
		return "package admin\n\nimport \"net/http\"\n\n// RequireAdmin guards admin.\n//\n" + comment + "\nfunc RequireAdmin(next http.Handler) http.Handler { return next }\n"
	}
	const (
		near = "1: this comment reads as a middleware mark, but a mark is a line comment that starts //templstack:middleware, with no white space after the slashes " +
			"or the colon, and nothing after it but the word publiccode: as written it marks nothing, and the directory would be served without the middleware"
		colon = "source.go:7:1: //templstack: middleware has white space after the colon, so gofmt takes it for a comment and rewrites it as one, which marks nothing: write //templstack:middleware"
	)
	const head = "package admin\n\nimport \"net/http\"\n\n"
	for file, want := range map[string]string{
		guard("// templstack:middleware"):              "source.go:7:" + near,
		guard("//\ttemplstack:middleware"):             "source.go:7:" + near,
		guard("//  templstack:middleware publiccode"):  "source.go:7:" + near,
		guard("// templstack: middleware"):             "source.go:7:" + near,
		guard("// templstack : middleware publiccode"): "source.go:7:" + near,
		guard("//templstack: middleware"):              colon,
		guard("//templstack:\tmiddleware publiccode"):  colon,
		// Not in a doc comment: a blank line below, above a variable.
		guard("// templstack:middleware\n"): "source.go:7:" + near,
		head + "// templstack:middleware\nvar RequireAdmin = func(next http.Handler) http.Handler { return next }\n": "source.go:5:" + near,
		// A block comment, and one word that is not publiccode.
		guard("/* templstack:middleware */"):        "source.go:7:" + near,
		guard("// templstack:middleware publicode"): "source.go:7:" + near,
		guard("/*\n   templstack: middleware\n*/"):  "source.go:7:" + near,
		// Prose stays a comment.
		guard("// templstack:middleware runs before every page"):           "",
		guard("// templstack:middleware publiccode keeps the code public"): "",
		guard("// templstack:error is heard on the document"):              "",
		guard("// The mark is templstack:middleware, see below."):          "",
		guard("/* templstack:middleware is the mark of a guard */"):        "",
	} {
		_, err := generateTreeOutput(t, map[string]map[string]string{
			"":      {"app.go": "package app" + homePage},
			"admin": {"guard.go": file, "index.go": page},
		})
		switch {
		case want != "" && !only(err, want):
			t.Errorf("%q: error %v, want %s", file, err, want)
		case want == "" && err != nil:
			t.Errorf("%q: error %v, want none", file, err)
		}
	}
	// Every mark: an attachment above the package clause.
	_, err := generateTreeOutput(t, map[string]map[string]string{
		"": {"app.go": "//templstack: attach example.com/lib/share\npackage app" + homePage},
	})
	const want = "source.go:1:1: //templstack: attach has white space after the colon, so gofmt takes it for a comment and rewrites it as one, which marks nothing: write //templstack:attach"
	if !only(err, want) {
		t.Errorf("attach: error %v, want %s", err, want)
	}
}

// only reports whether err is one error, which ends in want.
func only(err error, want string) bool {
	return err != nil && strings.HasSuffix(err.Error(), want) && !strings.Contains(err.Error(), "\n")
}
