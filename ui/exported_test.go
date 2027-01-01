package ui_test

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

// exported is every exported package-level name of ui, sorted: what an
// application writes by hand. Adding or removing one has to be a deliberate
// change of this list. What only generated code calls is in package
// ui/gen.
var exported = []string{
	"Action",
	"After",
	"AfterKeyed",
	"Again",
	"AllowRedirect",
	"AnswerWithPage",
	"Assets",
	"AssetsPath",
	"Audience",
	"Back",
	"BackOr",
	"CallPolicy",
	"CanonicalPath",
	"CodeRequest",
	"Cookie",
	"CopyText",
	"CopyTextOf",
	"Cx",
	"Debounce",
	"DescribedBy",
	"Direct",
	"DirectUpload",
	"Document",
	"Drop",
	"Emit",
	"EmitFor",
	"EndSession",
	"EndSessions",
	"ErrorPage",
	"Event",
	"Every",
	"ExitFullscreen",
	"Fail",
	"Failure",
	"FieldOption",
	"FileInfo",
	"FileSet",
	"Files",
	"Flash",
	"Flashed",
	"Form",
	"FormName",
	"FormOption",
	"FormRows",
	"FormTooLarge",
	"Go",
	"Head",
	"Hosts",
	"HostsFunc",
	"Invalid",
	"Invalidate",
	"InvalidateFor",
	"IsDataRequest",
	"IsNavigation",
	"IsPrefetch",
	"IsViewNavigation",
	"KeepValues",
	"Lang",
	"Latest",
	"LimitOption",
	"Live",
	"LiveOption",
	"LocalPath",
	"Moved",
	"NewContext",
	"NewEvent",
	"NewForm",
	"NewProc0",
	"NewProc1",
	"NewProc2",
	"NewProc3",
	"NewResource0",
	"NewResource1",
	"NewResource2",
	"NewResource3",
	"NewShard0",
	"NewShard1",
	"NewShard2",
	"NewShard3",
	"NewStream0",
	"NewStream1",
	"NewStream2",
	"NewStream3",
	"NoLimit",
	"NotFound",
	"NotNumber",
	"NotWholeNumber",
	"NotYesNo",
	"OnError",
	"OncePerRequest",
	"Overlap",
	"Page",
	"PageRegion",
	"Parts",
	"PlainHTTP",
	"PlainHTTPFunc",
	"PollIn",
	"PostToWorker",
	"Problem",
	"ProblemText",
	"Proc0",
	"Proc1",
	"Proc2",
	"Proc3",
	"ProcOption",
	"Queue",
	"Reconnect",
	"Redirect",
	"RefreshOption",
	"RefreshPage",
	"Refreshable",
	"Refreshes",
	"RegisterPages",
	"RenewSession",
	"Replace",
	"Request",
	"Resource0",
	"Resource1",
	"Resource2",
	"Resource3",
	"ResourceOption",
	"Restart",
	"Rule",
	"Rules",
	"SameOrigin",
	"Script",
	"Scripts",
	"Secret",
	"Sensitive",
	"ServerNavigation",
	"ServiceWorker",
	"Session",
	"SessionChanged",
	"SessionGone",
	"SessionNewsScript",
	"SetCookie",
	"Shard",
	"Shard0",
	"Shard1",
	"Shard2",
	"Shard3",
	"ShardOption",
	"SnapshotVisitor",
	"StartSession",
	"StayOption",
	"StoredFile",
	"Stream0",
	"Stream1",
	"Stream2",
	"Stream3",
	"StreamLimits",
	"StreamOption",
	"Styles",
	"TimeLimit",
	"TrustOrigin",
	"UploadExpired",
	"UploadFailed",
	"UploadLimit",
	"UploadNeedsScript",
	"UploadTooLarge",
	"ValidText",
	"Value",
	"Vibrate",
	"Worker",
	"Wrap",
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
		t.Errorf("exported names of ui:\n%s\nwant\n%s", strings.Join(names, " "), strings.Join(exported, " "))
	}
}
