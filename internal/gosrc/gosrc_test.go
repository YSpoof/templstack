package gosrc_test

import (
	"go/ast"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

func TestLoadGivesTypes(t *testing.T) {
	pkg, err := gosrc.Load("testdata/valid")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	ast.Inspect(pkg.Files[0], func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		found = true
		if got := pkg.Info.Types[call].Type.String(); got != "int" {
			t.Errorf("type of count.Get() = %s, want int", got)
		}
		return true
	})
	if !found {
		t.Fatal("no call found in testdata/valid")
	}
}

func TestLoadReportsTypeErrorWithPosition(t *testing.T) {
	_, err := gosrc.Load("testdata/broken")
	if err == nil {
		t.Fatal("Load succeeded, want a type error")
	}
	if !strings.Contains(err.Error(), "broken.go:4:9") {
		t.Errorf("error %q does not name broken.go:4:9", err)
	}
}
