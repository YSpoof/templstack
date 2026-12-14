package gosrc

import (
	"testing"
)

// Without cgo, a file that imports "C" is left out, as go build does, so it
// does not meet its //go:build !cgo stub.
func TestCgoOffLeavesCgoFilesOut(t *testing.T) {
	l := NewLoader()
	l.ctxt.CgoEnabled = false
	pkg, err := l.Load("testdata/cgostub", Overlay{})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Files) != 1 {
		t.Errorf("%d files checked, want the stub only", len(pkg.Files))
	}
	l = NewLoader()
	l.ctxt.CgoEnabled = true
	if pkg, err := l.Load("testdata/cgostub", Overlay{}); err != nil || len(pkg.Files) != 1 {
		t.Errorf("with cgo: %v, want the cgo file only", err)
	}
}

// An import already resolved is found again without a directory lookup:
// three loads of a package with three imports among its packages resolve
// each import path once.
func TestImportResolvesOnce(t *testing.T) {
	l := NewLoader()
	if err := l.Provide("testdata/provide/lib", Overlay{Files: map[string][]byte{"lib.go": []byte("package lib\n\ntype T int\n\nvar V T\n")}}); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := l.Load("testdata/provide/top", Overlay{}); err != nil {
			t.Fatal(err)
		}
	}
	if l.resolves > 2 {
		t.Errorf("%d directory lookups, want 2: lib and mid, each once", l.resolves)
	}
}
