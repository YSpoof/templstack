package templgen_test

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templgenerator "github.com/a-h/templ/generator"
	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/templgen"
)

// stockGenerate generates the template at path as templ's own generator
// does, in process, with the options templgen copies from `templ generate
// -path root` at the module's root (see TestSameBytesAsTempl, which compares
// with the command itself), and formats it.
func stockGenerate(t *testing.T, path string) []byte {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	module, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	name, err := filepath.Rel(module, abs)
	if err != nil {
		t.Fatal(err)
	}
	tf, err := parser.Parse(abs)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := templgenerator.Generate(tf, &b, templgenerator.WithVersion(templ.Version()), templgenerator.WithFileName(filepath.ToSlash(name))); err != nil {
		t.Fatal(err)
	}
	formatted, err := format.Source(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return formatted
}

// TestPlainTemplatesAsTempl generates the package testdata/plain, templates
// that use nothing of the framework, and requires each file to be the bytes
// templ's own generator writes: elements and attributes, control flow,
// children and calls of the other components, and <noscript>, <script>,
// <style>, <textarea> and <title> with static content. A plain element whose
// content calls a component is not among them: its content is wrapped in
// PlainChildren (testdata/golden/plaintext), since the component may write
// markers. The package has one generated file more, FormsFile, which
// registers the fingerprints of its components' browser forms.
func TestPlainTemplatesAsTempl(t *testing.T) {
	const dir = "testdata/plain"
	files, _, err := generator.Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	paths, _ := filepath.Glob(filepath.Join(dir, "*.templ"))
	if len(paths) != 5 || len(files) != len(paths)+1 || files[templgen.FormsFile] == nil {
		t.Fatalf("%d templates, %d generated files", len(paths), len(files))
	}
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), ".templ") + "_templ.go"
		if got, want := files[name], stockGenerate(t, path); !bytes.Equal(got, want) {
			t.Errorf("%s: templgen:\n%s\ntempl:\n%s", name, got, want)
		}
	}
}

// TestStockTest generates framework templates with templ's own generator
// into package stocktest, whose tests render them: testdata/families.templ
// there, and pagetest/textspace.templ, which templstack generate writes into
// pagetest, so that the two renders can be compared. UPDATE_GOLDEN=1 writes
// the files. The template of stocktest stays in testdata, so that
// templstack generate never generates it.
func TestStockTest(t *testing.T) {
	for from, path := range map[string]string{
		"stocktest/testdata/families.templ": "stocktest/families_stock.go",
		"pagetest/textspace.templ":          "stocktest/textspace_stock.go",
	} {
		got := bytes.Replace(stockGenerate(t, from), []byte("package pagetest"), []byte("package stocktest"), 1)
		if *update {
			if err := os.WriteFile(path, got, 0o666); err != nil {
				t.Fatal(err)
			}
		}
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s is not what templ's generator writes (%v); run the test with UPDATE_GOLDEN=1", path, err)
		}
	}
}
