package gosrc_test

import (
	"errors"
	"go/types"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// typeErrors flattens the errors.Join tree that Load returns.
func typeErrors(t *testing.T, err error) []types.Error {
	t.Helper()
	var list []types.Error
	for _, e := range err.(interface{ Unwrap() []error }).Unwrap() {
		var typeErr types.Error
		if !errors.As(e, &typeErr) {
			t.Fatalf("error %v is not a types.Error", e)
		}
		list = append(list, typeErr)
	}
	return list
}

func TestOverlayReplacesFileOnDisk(t *testing.T) {
	fixed := []byte("package broken\n\nfunc wrong() int {\n\treturn 1\n}\n")
	pkg, err := gosrc.NewLoader().Load("testdata/broken", gosrc.Overlay{Files: map[string][]byte{"broken.go": fixed}})
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Types.Scope().Lookup("wrong") == nil {
		t.Error("function wrong missing from the overlaid package")
	}
}

func TestOverlayAddsFileAndSkipsFileOnDisk(t *testing.T) {
	added := []byte("package broken\n\nfunc right() int { return 1 }\n")
	pkg, err := gosrc.NewLoader().Load("testdata/broken", gosrc.Overlay{
		Files: map[string][]byte{"added.go": added},
		Skip:  func(name string) bool { return name == "broken.go" },
	})
	if err != nil {
		t.Fatal(err)
	}
	scope := pkg.Types.Scope()
	if scope.Lookup("right") == nil || scope.Lookup("wrong") != nil {
		t.Errorf("scope holds %v, want right only", scope.Names())
	}
}

func TestOverlayErrorsFollowLineDirectives(t *testing.T) {
	src := []byte("package broken\n\nfunc other() int {\n\treturn /*line page.templstack:7:3*/\"text\"\n}\n")
	_, err := gosrc.NewLoader().Load("testdata/broken", gosrc.Overlay{
		Files: map[string][]byte{"other.go": src},
		Skip:  func(name string) bool { return name == "broken.go" },
	})
	if err == nil {
		t.Fatal("Load succeeded, want a type error")
	}
	list := typeErrors(t, err)
	if len(list) != 1 {
		t.Fatalf("got %d errors, want 1: %v", len(list), err)
	}
	pos := list[0].Fset.Position(list[0].Pos)
	if !strings.HasSuffix(pos.Filename, "/testdata/broken/page.templstack") || pos.Line != 7 || pos.Column != 3 {
		t.Errorf("position %v, want page.templstack:7:3", pos)
	}
}
