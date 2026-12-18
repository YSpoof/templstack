package templgen

import (
	"path/filepath"
	"strings"
	"testing"
)

// The packages of testdata/foreigngaps: the blocks of page call components
// of kit and nogen, other packages of the module; cmdapp and noforms have
// components and no forms file.
const foreignGapsDir = "testdata/foreigngaps"

// stopWarning is the warning of the block that starts at block and stops
// at the call at, both of page.templ, because its body does what.
func stopWarning(block, what, at string) string {
	return "page.templ:" + block + ": reads state but is rendered once on the server; the browser cannot render it again because its body " +
		what + " (at page.templ:" + at + ")"
}

// foreignGaps generates kit, then page, and returns page's generated
// source and its warnings joined by newlines.
func foreignGaps(t *testing.T) (string, string) {
	t.Helper()
	files, warnings := generateIn(t, NewRun(), foreignGapsDir+"/kit", foreignGapsDir+"/page")
	return string(files["page_templ.go"]), strings.Join(warnings, "\n")
}

// A block that calls a component of another package that renders a block
// of its own stops with stopNested.
func TestForeignNested(t *testing.T) {
	_, warnings := foreignGaps(t)
	if want := stopWarning("16:5", "calls kit.Toggle, which renders a block of its own", "17:4"); !strings.Contains(warnings, want) {
		t.Errorf("no warning\n%s\nin\n%s", want, warnings)
	}
}

// A block that calls a component of a package that does not generate
// stops with stopUnresolved, naming the first line of that package's
// error: here its file's own error, with the file's path.
func TestForeignUnresolved(t *testing.T) {
	_, warnings := foreignGaps(t)
	broken, _ := filepath.Abs(foreignGapsDir + "/nogen/nogen.templ")
	want := stopWarning("24:5", "calls nogen.Broken, whose package does not generate: "+broken+
		":11:58: the duration of on.Debounce has to be a constant, such as 300*time.Millisecond", "25:4")
	if !strings.Contains(warnings, want) {
		t.Errorf("no warning\n%s\nin\n%s", want, warnings)
	}
}

// A stream handle and a resource handle passed as arguments to components
// of another package: both blocks build, with no warning, and page
// registers kit's table as used.
func TestForeignStreamAndResourceHandles(t *testing.T) {
	src, warnings := foreignGaps(t)
	for _, name := range []string{"kit.Ticker", "kit.Count"} {
		if strings.Contains(warnings, name) {
			t.Errorf("a warning names %s:\n%s", name, warnings)
		}
	}
	for _, block := range []string{"func CallsTicker()", "func CallsCount()"} {
		body := src[strings.Index(src, block):]
		if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
			body = body[:end]
		}
		if !strings.Contains(body, "BlockOpen(") {
			t.Errorf("%s writes no block", block)
		}
	}
	if !strings.Contains(src, "RegisterUses(") {
		t.Error("page registers no table of kit")
	}
}

// A generic component of another package whose body reads a value of its
// type parameter's type stops the block that calls it, with its type
// argument written or inferred alike, naming the callee's own stop.
func TestForeignGenericExplicit(t *testing.T) {
	_, warnings := foreignGaps(t)
	for _, call := range []string{"48:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Boxed[int], whose body reads v of type T, which holds a type parameter", "57:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Boxed, whose body reads v of type T, which holds a type parameter"} {
		if !strings.Contains(warnings, "page.templ:"+call) {
			t.Errorf("no warning\n%s\nin\n%s", call, warnings)
		}
	}
}

// No forms file is written for a command, whose components' forms build,
// nor for a package none of whose components' forms build; one is for a
// package whose forms build.
func TestFormsFileWritten(t *testing.T) {
	for dir, want := range map[string]bool{"/cmdapp": false, "/noforms": false, "/kit": true} {
		files, _ := generateIn(t, NewRun(), foreignGapsDir+dir)
		if _, ok := files[FormsFile]; ok != want {
			t.Errorf("%s: forms file %v, want %v", dir, ok, want)
		}
	}
}

// The framework's own packages count as the module's only when the
// template is in the framework's module; another module's packages count
// by their own module, and a vendored copy of another module never does.
func TestSameModuleFramework(t *testing.T) {
	ui, _ := filepath.Abs("../../ui")
	page, _ := filepath.Abs(foreignGapsDir + "/page/page.templ")
	app, _ := filepath.Abs("testdata/vendorapp")
	inFramework := &rewriter{f: &file{templPath: page}}
	inApp := &rewriter{f: &file{templPath: filepath.Join(app, "app.templ")}}
	for _, c := range []struct {
		what     string
		r        *rewriter
		pkg, dir string
		want     bool
	}{
		{"the framework's package, inside the framework", inFramework, "github.com/yspoof/templstack/ui", ui, true},
		{"the framework's package, inside an application", inApp, "github.com/yspoof/templstack/ui", ui, false},
		{"the application's package", inApp, "example.com/app/internal/text", filepath.Join(app, "internal/text"), true},
		{"a vendored package", inApp, "github.com/gosimple/slug", filepath.Join(app, "vendor/github.com/gosimple/slug"), false},
	} {
		if got := c.r.sameModule(c.pkg, c.dir); got != c.want {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
	}
}
