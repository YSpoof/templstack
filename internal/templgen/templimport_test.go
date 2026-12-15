package templgen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generateTemplate generates a package of one template with the source src,
// in a directory that goes with the test, and returns the generated Go and
// the warnings, as file:line:column: message with the file's base name.
func generateTemplate(t *testing.T, src string) (generated string, warnings []string, err error) {
	t.Helper()
	dir := filepath.Join("testdata", "tmptemplimport")
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, "page.templ"), []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	files, warns, err := generator.Package(dir)
	if err != nil {
		return "", nil, err
	}
	for _, w := range warns {
		w.File = filepath.Base(w.File)
		warnings = append(warnings, w.Error())
	}
	return string(files["page_templ.go"]), warnings, nil
}

// importLines returns the import lines of the generated Go that name the
// templ package.
func importLines(generated string) []string {
	var out []string
	for line := range strings.Lines(generated) {
		if strings.HasSuffix(strings.TrimSpace(line), `"github.com/a-h/templ"`) {
			out = append(out, strings.TrimSpace(line))
		}
	}
	return out
}

// TestImportOfTempl: a template may import the templ package itself, which
// the generated file imports anyway: the import is dropped, alone or in a
// group, with or without the alias templ; another alias stays.
func TestImportOfTempl(t *testing.T) {
	const page = "templ Page() {\n\t<p>{ fmt.Sprint(1) }</p>\n}\n"
	for name, c := range map[string]struct {
		imports string
		uses    string
		want    []string // the import lines of templ in the generated file
	}{
		"single":           {"import \"github.com/a-h/templ\"\nimport \"fmt\"\n", "var _ templ.Component = Page()\n", []string{`import "github.com/a-h/templ"`}},
		"grouped":          {"import (\n\t\"fmt\"\n\t\"github.com/a-h/templ\"\n)\n", "var _ templ.Component = Page()\n", []string{`import "github.com/a-h/templ"`}},
		"grouped first":    {"import (\n\t\"github.com/a-h/templ\"\n\t\"fmt\"\n)\n", "var _ templ.Component = Page()\n", []string{`import "github.com/a-h/templ"`}},
		"alone in group":   {"import (\n\t\"github.com/a-h/templ\"\n)\nimport \"fmt\"\n", "var _ templ.Component = Page()\n", []string{`import "github.com/a-h/templ"`}},
		"named templ":      {"import templ \"github.com/a-h/templ\"\nimport \"fmt\"\n", "var _ templ.Component = Page()\n", []string{`import "github.com/a-h/templ"`}},
		"another alias":    {"import t \"github.com/a-h/templ\"\nimport \"fmt\"\n", "var _ t.Component = Page()\n", []string{`import "github.com/a-h/templ"`, `import t "github.com/a-h/templ"`}},
		"alias in a group": {"import (\n\t\"fmt\"\n\tt \"github.com/a-h/templ\"\n\t\"github.com/a-h/templ\"\n)\n", "var _ t.Component = Page()\n", []string{`import "github.com/a-h/templ"`, `t "github.com/a-h/templ"`}},
		"one line first":   {"import (\"github.com/a-h/templ\"; \"fmt\")\n", "var _ templ.Component = Page()\n", []string{`import "github.com/a-h/templ"`}},
		"one line last":    {"import (\"fmt\"; \"github.com/a-h/templ\")\n", "var _ templ.Component = Page()\n", []string{`import "github.com/a-h/templ"`}},
	} {
		t.Run(name, func(t *testing.T) {
			got, _, err := generateTemplate(t, "package page\n\n"+c.imports+"\n"+c.uses+"\n"+page)
			if err != nil {
				t.Fatal(err)
			}
			lines := importLines(got)
			if strings.Join(lines, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("import lines of templ %q, want %q\n%s", lines, c.want, got)
			}
		})
	}
}

// TestImportOfTemplKeepsPositions: dropping the import moves no later
// position: an error in the Go below it, and one in a template, point at the
// lines and columns of the file as written.
func TestImportOfTemplKeepsPositions(t *testing.T) {
	const src = "package page\n\nimport (\n\t\"github.com/a-h/templ\"\n)\n\nvar count int = \"text\"\n\ntempl Page() {\n\t<p>{ missing }</p>\n}\n"
	_, _, err := generateTemplate(t, src)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"page.templ:7:17: ", "page.templ:10:7: "} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("no error at %s in:\n%v", want, err)
		}
	}
}

// TestNoscriptOutsideHead: a <noscript> with an element around it in its file,
// none of them a <head>, is reported at its <, with the warning exit status
// of the command (cmd/templstack); one in a head, at any depth, and one at
// the top of a component, which may be placed in a head, are not.
func TestNoscriptOutsideHead(t *testing.T) {
	const warning = "a <noscript> element outside <head> makes every navigation to this page load the whole document; put it in <head> or leave it out (docs/navigation.md)"
	for name, c := range map[string]struct {
		body string
		want []string
	}{
		"body":         {"<body>\n\t\t<noscript>enable scripts</noscript>\n\t</body>", []string{"page.templ:5:3: " + warning}},
		"in a div":     {"<div>\n\t\t<div><noscript>x</noscript></div>\n\t</div>", []string{"page.templ:5:8: " + warning}},
		"in control":   {"if true {\n\t\t<p><noscript>x</noscript></p>\n\t}", []string{"page.templ:5:6: " + warning}},
		"two":          {"<body>\n\t\t<noscript>a</noscript>\n\t\t<noscript>b</noscript>\n\t</body>", []string{"page.templ:5:3: " + warning, "page.templ:6:3: " + warning}},
		"head":         {"<head>\n\t\t<noscript>x</noscript>\n\t</head>", nil},
		"top level":    {"<noscript>x</noscript>", nil},
		"in head div":  {"<head>\n\t\t<div><noscript>x</noscript></div>\n\t</head>", nil},
		"head in html": {"<html>\n\t<head>\n\t\t<noscript>x</noscript>\n\t</head>\n\t<body></body>\n</html>", nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, "package page\n\ntempl Page() {\n\t"+c.body+"\n}\n")
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(warnings, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("warnings:\n%s\nwant:\n%s", strings.Join(warnings, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}
