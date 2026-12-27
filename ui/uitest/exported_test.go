package uitest_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// exported is every exported name of uitest with its signature, sorted:
// package-level names, methods as Type.Method and struct fields as
// Type.Field. The package is a
// compatibility promise (design decision 1 of add-test-helpers), so adding
// or removing one has to be a deliberate change of this list.
var exported = []string{
	"Answer struct",
	"Answer.Body string",
	"Answer.Carried func(resource any, args ...any) *Answer",
	"Answer.Clean func() string",
	"Answer.Emitted func() []Event",
	"Answer.Flash func() (kind, text string)",
	"Answer.FormErrors func() map[string]string",
	"Answer.Header http.Header",
	"Answer.Item func(i int) *Answer",
	"Answer.LoadsDocument func() bool",
	"Answer.NotFetchedAhead func() bool",
	"Answer.Redirect func() string",
	"Answer.Refreshes func(item any) bool",
	"Answer.RefreshesPage func() bool",
	"Answer.Rendered func(p Placement) *Answer",
	"Answer.SentBack func() url.Values",
	"Answer.Shard func(shard any, n int) Placement",
	"Answer.Stable func() string",
	"Answer.Status int",
	"Answer.Stayed func() (stayed, keepValues bool)",
	"Answer.Viewed func() bool",
	"CapTimeLimits func(t testing.TB, d time.Duration)",
	"CapTimeLimitsForProcess func(d time.Duration)",
	"Client struct",
	"Client.Call func(proc any, args ...any) *Answer",
	"Client.Cookie func(name string) string",
	"Client.DirectHook func(page string, form any, hook string, body any) *Answer",
	"Client.Do func(r *http.Request) *Answer",
	"Client.Follow func(a *Answer) *Answer",
	"Client.FollowFrom func(from, a *Answer) *Answer",
	"Client.From func(origin string) *Client",
	"Client.Get func(path string) *Answer",
	"Client.HasView func(pattern string) bool",
	"Client.Header http.Header",
	"Client.Live func(page *Answer, resources ...LiveResource) *Live",
	"Client.Navigate func(path string) *Answer",
	"Client.NavigateFrom func(from *Answer, path string) *Answer",
	"Client.PageData func(path string, reads ...PageRead) *Answer",
	"Client.PastGuards func(stand func(http.Handler) http.Handler) *Client",
	"Client.PrefetchView func(from *Answer, path string, reads ...PageRead) *Answer",
	"Client.Refresh func(p Placement, args ...any) *Answer",
	"Client.RendersInBrowser func(pattern string) bool",
	"Client.Resource func(resource any, args ...any) *Answer",
	"Client.ResourceByName func(name string, args ...any) *Answer",
	"Client.Resources func() []ResourceInfo",
	"Client.SetCookie func(name, value string)",
	"Client.Showing func(placements ...Placement) *Client",
	"Client.ShowingResources func(sets ...ResourceSet) *Client",
	"Client.Stream func(stream any, args ...any) *Answer",
	"Client.StreamFirst func(n int, stream any, args ...any) *Answer",
	"Client.Submit func(page string, form any, values url.Values, options ...SubmitOption) *Answer",
	"Client.ViewNavigate func(from *Answer, path string, reads ...PageRead) *Answer",
	"Client.With func(t testing.TB) *Client",
	"DeclaredTimeLimits func() []TimeLimit",
	"Direct func(field, filename string, content []byte) SubmitOption",
	"Embedded func[T any](page *Answer, resource any, args ...any) (T, bool)",
	"Emits struct",
	"Emits.Taken func() []ServerEvent",
	"Event struct",
	"Event.Detail string",
	"Event.Name string",
	"File func(field, filename string, content []byte) SubmitOption",
	"FileType func(field, filename, contentType string, content []byte) SubmitOption",
	"Frames func[V any](a *Answer) (values []V, failed bool)",
	"InPlace func() SubmitOption",
	"InPlaceValues func(passwords ...string) SubmitOption",
	"Listening func(resource any) LiveResource",
	"ListeningAt func(resource any, gen uint64) LiveResource",
	"Live struct",
	"Live.Attach func(stream any, args ...any) (*Answer, int)",
	"Live.Close func()",
	"Live.Events func() []string",
	"Live.Next func() LiveFrame",
	"Live.Resources func() []string",
	"Live.Shards func() []string",
	"LiveFrame struct",
	"LiveFrame.Detail string",
	"LiveFrame.Kind string",
	"LiveFrame.Name string",
	"LiveFrame.Stream int",
	"LiveResource struct",
	"LiveValue func[V any](live *Live, f LiveFrame) V",
	"New func(t testing.TB, h http.Handler) *Client",
	"NewPlain func(t testing.TB, h http.Handler, host string) *Client",
	"PageRead struct",
	"Placement struct",
	"Read func(resource any, args ...any) PageRead",
	"RecordEmits func(t testing.TB) *Emits",
	"ResourceInfo struct",
	"ResourceInfo.Args []string",
	"ResourceInfo.Live bool",
	"ResourceInfo.Name string",
	"ResourceInfo.ZeroArgs func() []any",
	"ResourceSet struct",
	"ServerEvent struct",
	"ServerEvent.Audience string",
	"ServerEvent.Detail string",
	"ServerEvent.Name string",
	"Shown func(resource any, args ...any) ResourceSet",
	"Stored func(field, ref, name, typ string, size int64) SubmitOption",
	"StoredAsText func(field, text string) SubmitOption",
	"StoredExpired func(field, ref, name, typ string, size int64) SubmitOption",
	"SubmitOption struct",
	"TimeLimit struct",
	"TimeLimit.Kind string",
	"TimeLimit.Limit time.Duration",
	"TimeLimit.Name string",
	"Value func[R any](a *Answer) R",
}

func TestExportedNames(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	text := func(n ast.Node) string {
		var b bytes.Buffer
		if err := printer.Fprint(&b, fset, n); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	var names []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				if d.Recv == nil {
					names = append(names, d.Name.Name+" "+text(d.Type))
					continue
				}
				recv := d.Recv.List[0].Type
				if star, ok := recv.(*ast.StarExpr); ok {
					recv = star.X
				}
				names = append(names, recv.(*ast.Ident).Name+"."+d.Name.Name+" "+text(d.Type))
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						st, ok := s.Type.(*ast.StructType)
						if !ok {
							names = append(names, s.Name.Name+" "+text(s.Type))
							continue
						}
						names = append(names, s.Name.Name+" struct")
						for _, field := range st.Fields.List {
							for _, n := range field.Names {
								if n.IsExported() {
									names = append(names, s.Name.Name+"."+n.Name+" "+text(field.Type))
								}
							}
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								names = append(names, n.Name+" "+text(s.Type))
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, exported) {
		t.Errorf("exported names changed:\n got %q\nwant %q", names, exported)
		for _, n := range names {
			t.Log(n)
		}
	}
}
