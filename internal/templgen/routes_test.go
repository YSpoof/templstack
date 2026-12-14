package templgen_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// TestLinksFileKeptByDiscoveryRule: a generated links file takes part in
// the checks of its directory exactly when route discovery finds
// //templstack:links there, read from the parsed comments: not inside a
// block comment, and not hidden by a block comment line that starts with
// package. PackageImports lists the imports of the files that take part.
func TestLinksFileKeptByDiscoveryRule(t *testing.T) {
	const marker = "example.com/marker"
	linksFile := routes.Header + "\npackage links\n\nimport _ \"" + marker + "\"\n"
	for _, c := range []struct {
		name, file, src string
		want            bool
	}{
		{"directive", "links.go", "//templstack:links\npackage links\n", true},
		{"in a block comment", "links.go", "/*\n//templstack:links\n*/\npackage links\n", false},
		{"after a block comment with package", "links.go", "/*\npackage docs\n*/\n//templstack:links\npackage links\n", true},
		{"with an argument", "links.go", "//templstack:links now\npackage links\n", false},
		{"in a template", "links.templ", "//templstack:links\npackage links\n\ntempl Nothing() {\n}\n", true},
		{"in a template's block comment", "links.templ", "/*\n//templstack:links\n*/\npackage links\n\ntempl Nothing() {\n}\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "tmplinks")
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dir, 0o777); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(dir) })
			for name, src := range map[string]string{c.file: c.src, routes.LinksFileName: linksFile} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o666); err != nil {
					t.Fatal(err)
				}
			}
			imports, err := templgen.PackageImports(dir)
			if err != nil {
				t.Fatal(err)
			}
			if got := slices.Contains(imports, marker); got != c.want {
				t.Errorf("links file taken in: %v, want %v (imports %v)", got, c.want, imports)
			}
		})
	}
}
