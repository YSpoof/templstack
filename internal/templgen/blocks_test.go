package templgen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The construct table is the one list of what a block may hold: the
// builder asks it for each construct it writes (allow), every allowed row
// names cases of the coherence suite that exist
// (internal/coherence/blocks/view, its templates), and every stopping row is named by a
// warning of testdata/golden/blockstops.
func TestBlockConstructsCovered(t *testing.T) {
	dir, _ := filepath.Abs("testdata/golden/blockstops")
	_, warnings, err := New().Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	var cases []byte
	names, _ := filepath.Glob("../coherence/blocks/view/*.templ")
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		cases = append(cases, data...)
	}
	// A page's rows have their cases in the pages suite, its subdirectories
	// included.
	var pageCases []byte
	err = filepath.WalkDir("../coherence/pages/view", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(name) != ".templ" {
			return err
		}
		data, err := os.ReadFile(name)
		pageCases = append(pageCases, data...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	// The keys the builder asks for (allow) are exactly the allowed rows'.
	var source []byte
	for _, name := range []string{"blockjs.go", "blockbranches.go", "blockcapture.go", "blockmarkers.go", "blockbind.go", "blockcalls.go", "blockrowkeys.go", "blockstmts.go", "blockloops.go", "blockclass.go", "pageview.go", "blockchildren.go", "blockref.go", "blockspread.go", "blockgeneric.go", "blockhead.go", "pagestate.go", "blockisland.go", "blockform.go", "blocknotfound.go", "blockraw.go", "formhandles.go", "blockattrargs.go", "funcargs.go", "structargs.go"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		source = append(source, data...)
	}
	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`bb\.allow\("([a-zA-Z]+)"\)`).FindAllSubmatch(source, -1) {
		used[string(m[1])] = true
	}
	for _, c := range blockConstructs {
		if c.stop == "" && len(c.cases) == 0 {
			t.Errorf("%s: allowed without a case", c.name)
		}
		if c.stop == "" && !used[c.key] {
			t.Errorf("%s: the builder never asks for %q", c.name, c.key)
		}
		delete(used, c.key)
		suite := cases
		if c.page {
			suite = pageCases
		}
		for _, name := range c.cases {
			if !regexp.MustCompile(`(?m)^templ ` + name + `\(`).Match(suite) {
				t.Errorf("%s: the coherence suite has no case %s", c.name, name)
			}
		}
		if c.stop == "" || c.stop == "its message" {
			continue
		}
		phrase, _, _ := strings.Cut(c.stop, "%")
		found := false
		for _, w := range warnings {
			found = found || strings.Contains(w.Msg, "because its body "+phrase)
		}
		if !found {
			t.Errorf("%s: no warning names %q", c.name, phrase)
		}
	}
	for key := range used {
		t.Errorf("the builder asks for %q, which no row of the table allows", key)
	}
}

// sourceDir writes the one template file name with the source src into a
// directory under testdata that goes with the test, and returns it.
func sourceDir(t *testing.T, name, src string) string {
	t.Helper()
	dir, err := os.MkdirTemp("testdata", "tmpblocksource")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	return dir
}

// generateSource generates the package of sourceDir and returns the directory,
// the generated files and the warnings.
func generateSource(t *testing.T, name, src string) (string, map[string][]byte, ErrorList) {
	t.Helper()
	dir := sourceDir(t, name, src)
	abs, _ := filepath.Abs(dir)
	files, warnings, err := sharedNew().Package(abs)
	if err != nil {
		t.Fatal(err)
	}
	return dir, files, warnings
}

// generatedGo is generateSource for a source that must generate without a
// warning: it returns the Go of the file name.
func generatedGo(t *testing.T, name, src string) string {
	t.Helper()
	_, files, warnings := generateSource(t, name, src)
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	return string(files[strings.TrimSuffix(name, ".templ")+"_templ.go"])
}

// blockStatements matches the statements the rewrite writes around a block
// and around its lists of rows.
var blockStatements = regexp.MustCompile(`(?m)^\s*if templ_7745c5c3_Err = templstackref\.(Block|Rows)(Open|Close)\(.*\n.*\n.*\}\n`)

// A block changes nothing templ writes: the generated Go of a template with
// blocks is the Go of the same template with every block opted out, plus
// the statements of BlockOpen and BlockClose, RowsOpen and RowsClose, and
// the table.
func TestBlockEditsOnly(t *testing.T) {
	src, err := os.ReadFile("testdata/golden/blocks/blocks.templ")
	if err != nil {
		t.Fatal(err)
	}
	// Every structure of the templates gets the opt-out; the Go functions
	// before the first template keep theirs.
	head, templates, _ := strings.Cut(strings.ReplaceAll(string(src), "\t//templstack:static\n", ""), "\ntempl ")
	static := head + "\ntempl " + regexp.MustCompile(`(?m)^(\t+)(if|for|switch) `).ReplaceAllString(templates, "$1//templstack:static\n$1$2 ")
	dir, files, warnings := generateSource(t, "blocks.templ", static)
	// The opt-out stands before every structure, also those that read no
	// state, which it then warns about.
	warnings = slices.DeleteFunc(warnings, func(w Error) bool { return w.Msg == staticUseless })
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	golden, err := os.ReadFile("testdata/golden/blocks/blocks_templ.go.golden")
	if err != nil {
		t.Fatal(err)
	}
	// The opt-out lines move the lines of templ's errors, and the table's
	// key and the States' sites follow the directory.
	lines, keys, sites := regexp.MustCompile(`Line: [0-9]+,`), regexp.MustCompile(`"[0-9a-f]{8}\.`), regexp.MustCompile(`"[0-9a-f]{8}:`)
	cut := func(s string) string {
		s, _, _ = strings.Cut(s, "\n// init registers")
		s = strings.ReplaceAll(s, filepath.ToSlash(dir), "testdata/golden/blocks")
		return sites.ReplaceAllString(keys.ReplaceAllString(lines.ReplaceAllString(s, "Line: L,"), `"KEY.`), `"SITE:`)
	}
	// A block also wraps the float products of its own Go (FloatRows).
	withBlocks := cut(regexp.MustCompile(`float64\(([a-z]\*[a-z])\)`).ReplaceAllString(blockStatements.ReplaceAllString(string(golden), ""), "$1"))
	opted := cut(string(files["blocks_templ.go"]))
	if withBlocks != opted {
		t.Errorf("the Go with blocks, without their statements:\n%s\ndiffers from the Go with the blocks opted out:\n%s", withBlocks, opted)
	}
	if strings.Contains(opted, "BlockOpen") {
		t.Error("an opted-out block has BlockOpen")
	}
}

// A row whose state is in the component it calls is kept by the key of the
// component's element: the row enters its slot with that key, which the
// component's key function gives for the row's arguments.
func TestBlockComponentRowKey(t *testing.T) {
	dir, _ := filepath.Abs("testdata/golden/blocks")
	files, _, err := New().Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	src := string(files["blocks_templ.go"])
	if !regexp.MustCompile(`b\.row\(o\.length, b\.component\(\\"[0-9a-f]+\.[0-9]+\\", \(\(id\) => id\)\(v_id\)\)\)`).MatchString(src) {
		t.Errorf("no row slot keyed through counterRow's key:\n%s", src[strings.Index(src, "RegisterScript"):])
	}
}

// A block changes no Go outside its own statement: a component it would
// call whose float product needs a conversion stops it instead.
func TestBlockLeavesComponentGo(t *testing.T) {
	dir, _ := filepath.Abs("testdata/golden/blockstops")
	files, _, err := New().Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	if src := string(files["stops_templ.go"]); !strings.Contains(src, "templ.JoinStringErrs(x*x + 1)") {
		t.Error("the Go of scaled was changed for a block")
	}
}

// A row's call of a component is the block's own Go: its float product is
// wrapped once, though the row's key reads the call's arguments too.
func TestBlockRowArgumentsWrappedOnce(t *testing.T) {
	dir, _ := filepath.Abs("testdata/golden/blocks")
	files, _, err := New().Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	src := string(files["blocks_templ.go"])
	if !strings.Contains(src, "floatRow(float64(f*f)+1)") || strings.Contains(src, "float64(float64(f*f))") {
		t.Errorf("the row's product is not wrapped exactly once:\n%s", src[strings.Index(src, "func FloatRows"):][:1500])
	}
}

// Every function of the block builder that writes markup (write, literal,
// line) asks the construct table for its construct (allow) itself, but the
// writing primitives and the structure around constructs listed here: a new
// write path cannot skip the table.
func TestBlockWritesAskTheTable(t *testing.T) {
	structural := map[string]bool{
		"line": true, "flush": true, "write": true, "literal": true, // the primitives
		"nodes": true,                // the space templ writes between nodes (text)
		"enter": true, "leave": true, // a scope's slot name (scope)
		"finish": true,
	}
	fset := token.NewFileSet()
	for _, name := range []string{"blockjs.go", "blockbranches.go", "blockmarkers.go", "blockbind.go", "blockcalls.go", "blockrowkeys.go"} {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || structural[fd.Name.Name] {
				continue
			}
			writes, asks := false, false
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
						switch sel.Sel.Name {
						case "write", "literal", "line":
							writes = true
						case "allow":
							asks = true
						}
					}
				}
				return true
			})
			if writes && !asks {
				t.Errorf("%s: %s writes without asking the construct table (allow)", name, fd.Name.Name)
			}
		}
	}
}
