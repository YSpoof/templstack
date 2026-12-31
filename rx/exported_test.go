package rx_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// exported is every exported package-level name of rx, sorted. Templates
// import rx with a dot, so each name can meet a name of the importing
// package: adding or removing one has to be a deliberate change of this
// list. The forms that generated code writes are in package rx/ref.
var exported = []string{
	"AlignCenter",
	"AlignEnd",
	"AlignNearest",
	"AlignStart",
	"Append",
	"Attr",
	"Attrs",
	"Bind",
	"BindAt",
	"BindField",
	"BindGroup",
	"BindOption",
	"Broadcast",
	"Class",
	"Computed",
	"ConfirmLeave",
	"Debounce",
	"Derived",
	"DetailOf",
	"Dispatch",
	"Effect",
	"ElementByID",
	"ElementRef",
	"Event",
	"Format",
	"If",
	"Join",
	"Keep",
	"Lazy",
	"Leader",
	"LiveState",
	"LocalStorage",
	"Memory",
	"NewBroadcastState",
	"NewLocalState",
	"NewMemoryState",
	"NewQueryFlagState",
	"NewQueryState",
	"NewSessionState",
	"NewSnapshotState",
	"OptionValue",
	"ParseDecimal",
	"ParseInt",
	"ParsedInt",
	"Query",
	"QueryFlag",
	"QueryHandle",
	"Ref",
	"ScrollOption",
	"SessionStorage",
	"Signal",
	"Smooth",
	"Snapshot",
	"SnapshotHandle",
	"State",
	"StoredHandle",
	"Style",
	"Text",
	"With",
	"Without",
}

func TestExportedNames(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var names []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					names = append(names, d.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							names = append(names, s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								names = append(names, n.Name)
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, exported) {
		t.Errorf("exported names of rx:\n%s\nwant\n%s", strings.Join(names, " "), strings.Join(exported, " "))
	}
}
