package transpile_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile"
)

const targetRule = " depends on the target the binary is built for: "

// TestTargetConstant: a constant whose value depends on the build target is
// refused, wherever it is folded: the generated code would hold the value
// of the machine that generates, and a server built for another target
// renders another.
func TestTargetConstant(t *testing.T) {
	for key, constant := range map[string]string{
		"targetOS":        "runtime.GOOS",
		"targetText":      "runtime.GOOS",
		"targetArch":      "runtime.GOARCH",
		"targetSeparator": "os.PathSeparator",
		"targetList":      "os.PathListSeparator",
		"targetFilepath":  "filepath.Separator",
		"targetPathList":  "filepath.ListSeparator",
		"targetDevNull":   "os.DevNull",
		"targetFlag":      "os.O_CREATE",
		"targetSyscall":   "syscall.O_CREAT",
		"targetOwn":       "ownSeparator, which reads os.PathSeparator,",
		"targetTwice":     "sepLength, which reads ownSeparator, which reads os.PathSeparator,",
		"targetRepeated":  "secondMark, which reads os.PathSeparator,",
		"targetLen":       "ownSeparator, which reads os.PathSeparator,",
		"targetArray":     "sepLength, which reads ownSeparator, which reads os.PathSeparator,",
		"targetDeclared":  "sepLength, which reads ownSeparator, which reads os.PathSeparator,",
		"targetKeyedLen":  "os.PathSeparator",
		"targetKeyedVar":  "os.PathSeparator",
		"targetConverted": "sepLength, which reads ownSeparator, which reads os.PathSeparator,",
		"targetBuilt":     "target.Built, declared in built.go, a file with build constraints,",
		"targetLocal":     "here, which reads runtime.GOOS,",
		"targetSwitch":    "runtime.GOOS",
		"targetCase":      "runtime.GOOS",
		"targetDelay":     "sepLength, which reads ownSeparator, which reads os.PathSeparator,",
		"targetFile":      "runtime.GOOS",
		"targetElement":   "runtime.GOOS",
	} {
		js, err := apiCase(t, key)
		if want := "the constant " + constant + targetRule; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %s, error %v, want %q", key, js.Source, err, want)
		}
	}
}

// TestEveryTargetConstant: a constant that is the same on every target the
// framework compiles for is translated. An int has 64 bits on all of them
// (internal/render). A derived constant of a package whose syntax the
// translator does not get is not followed.
func TestEveryTargetConstant(t *testing.T) {
	for key, want := range map[string]string{
		"everyDuration":   "() => 2000000000n",
		"everyStatus":     "() => 200n",
		"everyPi":         "() => 3.141592653589793",
		"everyLen":        "() => 3n",
		"everyArray":      "() => 7n",
		"everyKeyedLen":   "() => 2n",
		"everyOwn":        "(n) => $.mul(n, 20n)",
		"everyEnum":       "(today) => (today === 2n)",
		"everyOther":      "(n) => $.mul(n, 20n)",
		"everyOtherEnum":  "() => 2n",
		"everyReadOnly":   "() => 0n",
		"everyMaxInt":     "(n) => (n === 9223372036854775807n)",
		"everyWordSize":   "() => 64n",
		"everyUnfollowed": `() => "in/"`,
	} {
		if js, err := apiCase(t, key); err != nil || js.Source != want {
			t.Errorf("%s: %s, %v, want %s", key, js.Source, err, want)
		}
	}
}

// TestTargetConstantFiles: a constant declared in a file built for some
// targets only is refused as a function is (TestBuildConstraints); one of a
// file that only imports "C" is plain Go.
func TestTargetConstantFiles(t *testing.T) {
	const base = "package p\n\nconst base = 3\n"
	for name, file := range map[string]struct {
		src     string
		refused bool
	}{
		"money_linux.go": {base, true},
		"tagged.go":      {"//go:build prod\n\n" + base, true},
		"money.go":       {base, false},
		"cgo.go":         {"package p\n\nimport \"C\"\n\nconst base = 3\n", false},
	} {
		js, err := translateRate(t, name, file.src, "package p\n\nfunc rate() int { return base }\n")
		want := "in function rate: the constant base, declared in " + name + ", a file with build constraints," + targetRule
		switch {
		case !file.refused && (err != nil || js.Source == ""):
			t.Errorf("%s: %v", name, err)
		case file.refused && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
	}
}

// TestTargetConstantUndottedModule: a constant of a module without a dot in
// its path, whose syntax the translator does not get, is refused by the
// constraints of its file as any other module's is.
func TestTargetConstantUndottedModule(t *testing.T) {
	for name, src := range map[string]string{
		"limits_linux.go": "package limits\n\nconst Max = 10\n",
		"tagged.go":       "//go:build prod\n\npackage limits\n\nconst Max = 10\n",
		"limits.go":       "package limits\n\nconst Max = 10\n",
	} {
		fset, file := token.NewFileSet(), filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(file, []byte(src), 0o666); err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
		var limits *types.Package
		check := func(path, file string, src any) *ast.File {
			f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			config := types.Config{Importer: importerFunc(func(string) (*types.Package, error) { return limits, nil })}
			if limits, err = config.Check(path, fset, []*ast.File{f}, info); err != nil {
				t.Fatal(err)
			}
			return f
		}
		check("shared/limits", file, nil)
		page := check("p", "page.go", "package p\n\nimport \"shared/limits\"\n\nvar Page = limits.Max\n")
		_, err := transpile.Expr(fset, info, []*ast.File{page}, page.Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0])
		want := "the constant limits.Max, declared in " + name + ", a file with build constraints," + targetRule
		switch {
		case name == "limits.go" && err != nil:
			t.Errorf("%s: %v", name, err)
		case name != "limits.go" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
	}
}

// TestTargetConstantMessage: TargetConstant, for the constants the
// generator folds itself, gives the message of a refused expression, with
// the packages of Sources too, and "" for any other expression.
func TestTargetConstantMessage(t *testing.T) {
	pkg, cross := load(t, apiPackage), loadCross(t)
	for key, constant := range map[string]string{
		"targetText":     "runtime.GOOS",
		"targetTwice":    "sepLength, which reads ownSeparator, which reads os.PathSeparator,",
		"everyDuration":  "",
		"everyMaxInt":    "",
		"everyKeyedLen":  "",
		"targetKeyedLen": "os.PathSeparator",
	} {
		got := transpile.TargetConstant(pkg.Fset, pkg.Info, pkg.Files, findCase(t, pkg, key))
		if constant == "" && got != "" || constant != "" && !strings.HasPrefix(got, "the constant "+constant+targetRule) {
			t.Errorf("%s: %q", key, got)
		}
	}
	separator := findCase(t, cross.pkg, "crossSeparator")
	if got := transpile.TargetConstant(cross.pkg.Fset, cross.pkg.Info, cross.pkg.Files, separator, cross.sources); !strings.HasPrefix(got, "the constant target.Separator, which reads os.PathSeparator,"+targetRule) {
		t.Errorf("crossSeparator: %q", got)
	}
	if got := transpile.TargetConstant(nil, nil, nil, nil); got != "" {
		t.Errorf("no expression: %q", got)
	}
}

// importerFunc is a function as a types.Importer.
type importerFunc func(path string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }

// TestPromotedSized: under BrowserLocals the receiver of a method promoted
// from an embedded struct that holds a sized integer is a capture of code
// n; it is refused where captures travel (testdata/rejected/methods.go).
func TestPromotedSized(t *testing.T) {
	pkg := load(t, rejectedPackage)
	js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, findCase(t, pkg, "promotedSized"), transpile.BrowserLocals)
	if err != nil || js.Codes != "n" {
		t.Errorf("codes %q, %v: %s", js.Codes, err, js.Source)
	}
}
