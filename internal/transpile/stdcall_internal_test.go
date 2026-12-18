package transpile

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestEveryFormatFunction: each exported function of package format is
// mapped to a helper that browser/format.js exports and browser/expr.js
// exposes. format's own tests check its table rows and differential.
func TestEveryFormatFunction(t *testing.T) {
	twins, err := os.ReadFile("../../browser/format.js")
	if err != nil {
		t.Fatal(err)
	}
	expr, err := os.ReadFile("../../browser/expr.js")
	if err != nil {
		t.Fatal(err)
	}
	reexport := regexp.MustCompile(`(?m)^export \{([^}]*)\} from "\./format\.js";$`).FindSubmatch(expr)
	if reexport == nil {
		t.Fatal(`browser/expr.js has no export { … } from "./format.js"`)
	}
	exposed := map[string]bool{}
	for _, name := range strings.Split(string(reexport[1]), ",") {
		exposed[strings.TrimSpace(name)] = true
	}
	for _, name := range exportedFuncs(t, "../../format") {
		helper, ok := stdCalls[[2]string{formatPath, name}]
		switch {
		case !ok:
			t.Errorf("format.%s has no stdCalls entry", name)
		case !strings.Contains(string(twins), "\nexport const "+helper+" = "):
			t.Errorf("browser/format.js does not export %s, the twin of format.%s", helper, name)
		case !exposed[helper]:
			t.Errorf("browser/expr.js does not re-export %s, the twin of format.%s", helper, name)
		}
	}
	for key, helper := range stdCalls {
		if key[0] == formatPath || key[0] == templPath || key[0] == "net/url" || key == [2]string{"strings", "ToUpper"} || key == [2]string{"strings", "ToLower"} {
			if !exposed[helper] {
				t.Errorf("browser/expr.js does not re-export %s from format.js, the twin of %s.%s", helper, key[0], key[1])
			}
		}
	}
}

// exportedFuncs lists the exported functions of the package in dir, test
// files left out.
func exportedFuncs(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
				names = append(names, fn.Name.Name)
			}
		}
	}
	if len(names) == 0 {
		t.Fatalf("no exported function in %s", dir)
	}
	return names
}
