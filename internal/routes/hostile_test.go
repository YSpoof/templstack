package routes_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
)

// generateTreeOutput generates the tree given as source files by directory,
// below the module example.com/app; each directory's package is the one its
// files declare.
func generateTreeOutput(t *testing.T, tree map[string]map[string]string) (*routes.Output, error) {
	t.Helper()
	fset := token.NewFileSet()
	var dirs []routes.Dir
	for rel, files := range tree {
		d := routes.Dir{Rel: rel, ImportPath: strings.TrimSuffix("example.com/app/"+rel, "/"), Root: rel == ""}
		for name, src := range files {
			file, err := parser.ParseFile(fset, rel+"/source.go", src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			d.Package = file.Name.Name
			d.Files = append(d.Files, routes.File{Name: name, Syntax: file})
		}
		dirs = append(dirs, d)
	}
	return routes.GenerateOutput(routes.Config{Fset: fset}, dirs)
}

const (
	templImport  = "\n\nimport \"github.com/a-h/templ\"\n\n"
	hostileHome  = "package app" + templImport + "//templstack:page\nfunc Home() templ.Component { return nil }\n"
	hostileLinks = "//templstack:links\npackage links\n"
)

// TestFileNamesWithoutSegment: the name of a page's or an endpoint's file
// is checked also when it gives no segment of the URL (a parameter stands
// for it, or the name is index with something after its last dot): the
// links file writes the name in a comment, where a line break would end the
// comment and the rest of the name would be Go of the links package.
func TestFileNamesWithoutSegment(t *testing.T) {
	const page = "package posts" + templImport + "//templstack:page\nfunc Post(id string) templ.Component { return nil }\n"
	const index = "package posts" + templImport + "//templstack:page\nfunc Index() templ.Component { return nil }\n"
	const endpoint = "package posts\n\nimport \"net/http\"\n\n//templstack:handler GET\nfunc Feed(w http.ResponseWriter, r *http.Request, id string) {}\n"
	for _, c := range []struct{ name, src string }{
		{"post\nfunc init() { panic(1) }\n//x.go", page},
		{"post.go\nvar Injected = 1", page},
		{"index.go\nvar Injected = 1", index},
		{"a b.go", page},
		{"feed\nvar Injected = 1\n//x.go", endpoint},
	} {
		out, err := generateTreeOutput(t, map[string]map[string]string{
			"":      {"app.go": hostileHome},
			"links": {"links.go": hostileLinks},
			"posts": {c.name: c.src},
		})
		const want = "file and directory names in a route tree may use letters, digits, '-', '_', '.' and '~'"
		if err == nil {
			t.Errorf("%q: no error; links file:\n%s", c.name, out.Links.Source)
		} else if !strings.Contains(err.Error(), want) {
			t.Errorf("%q: error %v, want one with %q", c.name, err, want)
		}
	}
}

// TestDirectoryParameterTypeAsParsed: the type of //templstack:param is the
// expression the generator parsed, not the word as written, which may hold a
// comment: the handler and the links read an int as an int.
func TestDirectoryParameterTypeAsParsed(t *testing.T) {
	for typ, reader := range map[string]string{"int/**/": "templstackInt(", "string/**/": "templstackString(", "int//x": "templstackInt("} {
		out, err := generateTreeOutput(t, map[string]map[string]string{
			"":         {"app.go": hostileHome},
			"links":    {"links.go": hostileLinks},
			"posts/id": {"index.go": "//templstack:param id " + typ + "\npackage id" + templImport + "//templstack:page\nfunc Post() templ.Component { return nil }\n"},
		})
		if err != nil {
			t.Errorf("%s: %v", typ, err)
			continue
		}
		if want := reader + `templstackR.PathValue("id"))`; !strings.Contains(string(out.Source), want) {
			t.Errorf("%s: the handler does not read the value with %s", typ, want)
		}
		if want := reader + `"PostsIdPost", "id", id)`; !strings.Contains(string(out.Links.Source), want) {
			t.Errorf("%s: the link does not write the value with %s:\n%s", typ, want, out.Links.Source)
		}
	}
	// A page that takes the parameter with the same type is the same type.
	_, err := generateTreeOutput(t, map[string]map[string]string{
		"":         {"app.go": hostileHome},
		"posts/id": {"index.go": "//templstack:param id int/**/\npackage id" + templImport + "//templstack:page\nfunc Post(id int) templ.Component { return nil }\n"},
	})
	if err != nil {
		t.Errorf("page taking the parameter: %v", err)
	}
}

// TestSharedURLOtherMiddleware: two directories with one URL (my_admin and
// my-admin are both /my-admin) and other middleware are an error, as with
// other error pages: an unknown path below the URL would run the middleware
// of whichever directory's name sorts first, so /my-admin/nothing could
// answer outside the guard of my_admin and tell which of its pages exist.
func TestSharedURLOtherMiddleware(t *testing.T) {
	const guard = "\n\nimport \"net/http\"\n\n//templstack:middleware\nfunc Guard(next http.Handler) http.Handler { return next }\n"
	page := func(pkg, name string) string {
		return "package " + pkg + templImport + "//templstack:page\nfunc " + name + "() templ.Component { return nil }\n"
	}
	_, err := generateTreeOutput(t, map[string]map[string]string{
		"":         {"app.go": hostileHome},
		"my_admin": {"guard.go": "package a" + guard, "a.go": page("a", "A")},
		"my-admin": {"b.go": page("b", "B")},
	})
	const want = "directory my_admin has the URL /my-admin, as directory my-admin has, but other middleware serves it"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error %v, want one with %q", err, want)
	}
	// The same middleware above both is no error.
	_, err = generateTreeOutput(t, map[string]map[string]string{
		"":         {"app.go": hostileHome, "guard.go": "package app" + guard},
		"my_admin": {"a.go": page("a", "A")},
		"my-admin": {"b.go": page("b", "B")},
	})
	if err != nil {
		t.Errorf("one middleware above both: %v", err)
	}
}
