package gosrc_test

import (
	"go/ast"
	"go/types"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// importedBy loads testdata/source/user with a new loader and returns the
// loader and the package user imports under name.
func importedBy(t *testing.T, name string) (*gosrc.Loader, *types.Package) {
	t.Helper()
	return importedByWith(t, gosrc.NewLoader(), name)
}

// Source checks an imported package again with its bodies and full type
// information; the types it imports are the importer's, so they are
// identical to the ones the importing package sees.
func TestSource(t *testing.T) {
	loader, lib := importedBy(t, "lib")
	info, files, err := loader.Source(lib)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("Source gave %d files", len(files))
	}
	decl := files[0].Decls[1].(*ast.FuncDecl)
	if decl.Body == nil || len(info.Types) == 0 {
		t.Fatal("no body or no type information")
	}
	double := info.Defs[decl.Name].(*types.Func)
	if double.Pkg().Path() != lib.Path() {
		t.Errorf("checked as %s, want %s", double.Pkg().Path(), lib.Path())
	}
	want := lib.Scope().Lookup("Double").(*types.Func).Signature().Params().At(0).Type()
	if got := double.Signature().Params().At(0).Type(); !types.Identical(got, want) {
		t.Errorf("parameter type %v is not the importer's %v", got, want)
	}
	if again, _, _ := loader.Source(lib); again != info {
		t.Error("a second Source checked the package again")
	}
	if dir := loader.Dir(lib); !strings.HasSuffix(dir, "testdata/source/lib") {
		t.Errorf("Dir gave %q", dir)
	}
	if err := loader.Provide("testdata/source/lib", gosrc.Overlay{}); err != nil {
		t.Fatal(err)
	}
	if dir := loader.Dir(lib); dir != "" {
		t.Errorf("Dir after Provide gave %q, want none", dir)
	}
	if again, _, err := loader.Source(lib); err == nil || again != nil {
		t.Errorf("Source after Provide gave %v, %v; want an error: the package is no longer imported", again, err)
	}
}

// The package Source checked is the imported one for Dir and Source: a
// function its syntax calls, of its own package, is found as one the
// importer's package names; Provide drops it as the imported one.
func TestSourceOwnPackage(t *testing.T) {
	loader, lib := importedBy(t, "lib")
	info, files, err := loader.Source(lib)
	if err != nil {
		t.Fatal(err)
	}
	checked := info.Defs[files[0].Decls[1].(*ast.FuncDecl).Name].Pkg()
	if checked == lib {
		t.Fatal("Source gave the imported package; the test needs the one it checked")
	}
	if dir := loader.Dir(checked); dir == "" || dir != loader.Dir(lib) {
		t.Errorf("Dir gave %q, want the imported package's %q", dir, loader.Dir(lib))
	}
	if again, _, err := loader.Source(checked); err != nil || again != info {
		t.Errorf("Source of the checked package gave %v, %v; want what Source gave for the imported one", again, err)
	}
	if err := loader.Provide("testdata/source/lib", gosrc.Overlay{}); err != nil {
		t.Fatal(err)
	}
	if dir := loader.Dir(checked); dir != "" {
		t.Errorf("Dir after Provide gave %q, want none", dir)
	}
}

// Provide drops what Source kept: the package imported again is checked
// again with the files Provide gave.
func TestSourceAfterProvide(t *testing.T) {
	loader, lib := importedBy(t, "lib")
	if _, _, err := loader.Source(lib); err != nil {
		t.Fatal(err)
	}
	src := "package lib\n\nimport \"github.com/yspoof/templstack/internal/gosrc/testdata/source/dep\"\n\nfunc Double(c dep.Cents) dep.Cents { return c + c }\n"
	if err := loader.Provide("testdata/source/lib", gosrc.Overlay{Files: map[string][]byte{"lib.go": []byte(src)}}); err != nil {
		t.Fatal(err)
	}
	_, lib = importedByWith(t, loader, "lib")
	_, files, err := loader.Source(lib)
	if err != nil {
		t.Fatal(err)
	}
	ret := files[0].Decls[1].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt)
	if got := types.ExprString(ret.Results[0]); got != "c + c" {
		t.Errorf("body returns %s, want the provided c + c", got)
	}
}

// importedByWith loads testdata/source/user with loader.
func importedByWith(t *testing.T, loader *gosrc.Loader, name string) (*gosrc.Loader, *types.Package) {
	t.Helper()
	user, err := loader.Load("testdata/source/user", gosrc.Overlay{})
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range user.Types.Imports() {
		if imp.Name() == name {
			return loader, imp
		}
	}
	t.Fatalf("user does not import %s", name)
	return nil, nil
}

// A package whose bodies do not type-check imports, but Source gives the
// error.
func TestSourceError(t *testing.T) {
	loader, bad := importedBy(t, "bad")
	if _, _, err := loader.Source(bad); err == nil || !strings.Contains(err.Error(), "undefined: missing") {
		t.Errorf("Source: %v, want undefined: missing", err)
	}
}
