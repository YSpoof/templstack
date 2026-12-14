package gosrc_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// Files the build leaves out are not checked: a //go:build ignore file of
// package main and the other platform's half of a pair.
func TestLoadFollowsBuildConstraints(t *testing.T) {
	if _, err := gosrc.Load("testdata/constrained"); err != nil {
		t.Fatal(err)
	}
}

// Provide gives an imported package files that are not on disk, also when
// the directory holds no Go file at all, and replaces what the loader
// imported before.
func TestProvide(t *testing.T) {
	loader := gosrc.NewLoader()
	if _, err := loader.Load("testdata/provide/user", gosrc.Overlay{}); err == nil {
		t.Fatal("Load succeeded without the package's files")
	}
	lib := "testdata/provide/lib"
	if err := loader.Provide(lib, gosrc.Overlay{Files: map[string][]byte{"lib.go": []byte("package lib\n\nconst N = 1\n")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := loader.Load("testdata/provide/user", gosrc.Overlay{}); err != nil {
		t.Fatalf("with the provided files: %v", err)
	}
	if err := loader.Provide(lib, gosrc.Overlay{Files: map[string][]byte{"lib.go": []byte("package lib\n\nconst N = \"text\"\n")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := loader.Load("testdata/provide/user", gosrc.Overlay{}); err == nil || !strings.Contains(err.Error(), "cannot use lib.N") {
		t.Errorf("after providing new files: %v, want the type error the new files cause", err)
	}
}

// SetInclude decides for files on disk, instead of Overlay.Skip.
func TestSetInclude(t *testing.T) {
	loader := gosrc.NewLoader()
	loader.SetInclude(func(path string) bool { return filepath.Base(path) != "a.go" })
	pkg, err := loader.Load("testdata/constrained", gosrc.Overlay{Skip: func(string) bool { return true }})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Files) != 1 {
		t.Errorf("%d files checked, want the one platform file", len(pkg.Files))
	}
}

// Providing a package again drops the cached packages that import it, also
// indirectly, so a package that imports both sees one version of it.
func TestProvideDropsDependents(t *testing.T) {
	loader := gosrc.NewLoader()
	lib := gosrc.Overlay{Files: map[string][]byte{"lib.go": []byte("package lib\n\ntype T int\n\nvar V T\n")}}
	for i := range 2 {
		if err := loader.Provide("testdata/provide/lib", lib); err != nil {
			t.Fatal(err)
		}
		if _, err := loader.Load("testdata/provide/top", gosrc.Overlay{}); err != nil {
			t.Fatalf("load %d: %v", i+1, err)
		}
	}
}

// A package that imports "C" is checked without the cgo tool.
func TestCgoImport(t *testing.T) {
	if _, err := gosrc.Load("testdata/cgouser"); err != nil {
		t.Fatal(err)
	}
}
