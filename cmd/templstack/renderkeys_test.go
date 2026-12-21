package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// A package with render keys gets one note line after its warnings, which
// changes neither the exit status nor the warnings; a package whose key is
// peeked in a seed and followed by an Effect has none, and gets nothing.
func TestRenderKeysNote(t *testing.T) {
	dir := copyTree(t)
	writeFiles(t, dir, map[string]string{
		"a/page.templ": "package a\n\nimport . \"github.com/yspoof/templstack/rx\"\n\ntempl Page() {\n\t{{ q := Query(ctx, \"q\", \"\") }}\n\t{{ n := q.Get() }}\n\t{{ p := Query(ctx, \"p\", 1) }}\n\t{{ s := State(ctx, p.Get()) }}\n\t<p>{ n } { s.Get() }</p>\n}\n",
		"b/page.templ": "package b\n\nimport . \"github.com/yspoof/templstack/rx\"\n\ntempl Page() {\n\t{{ q := Query(ctx, \"q\", \"\") }}\n\t{{ s := State(ctx, q.Peek()) }}\n\t<p>{ s.Get() }</p>\n\t@Effect(q.Get(), func(v string) { s.Set(v) })\n}\n",
	})
	status, stderr := runIn(t, dir, "generate", "a", "b")
	const want = "a: note: 2 keys of URL state in 1 template are render keys: a link, a GET form or a history move that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one\n"
	if status != 0 || stderr != want {
		t.Errorf("status %d, standard error %q; want 0, %q", status, stderr, want)
	}
}

// templstack generate -explain lists each render key under the page that
// declares it, with the use that makes it one, and -explain=all -json
// carries them as renderKeys: testdata/explain_renderkeys.golden.
func TestExplainRenderKeys(t *testing.T) {
	c := collecting(t, "cmd/templstack/testdata/renderkeys")
	var out bytes.Buffer
	c.explain(&out)
	c.explainComponents(&out)
	c.explainAll(&out, true)
	checkGolden(t, "testdata/explain_renderkeys.golden", out.Bytes())
}

// templstack dev prints a package's note on the first generation of the
// run and then only when its render keys change: two rebuilds without a
// change print it once, a rebuild after a key becomes a render key prints
// it again, with the count as now.
func TestDevRenderKeysNoteOnChange(t *testing.T) {
	dir := copyTree(t)
	const page = "package a\n\nimport . \"github.com/yspoof/templstack/rx\"\n\ntempl Page() {\n\t{{ q := Query(ctx, \"q\", \"\") }}\n\t{{ n := q.Get() }}\n\t{{ p := Query(ctx, \"p\", 1) }}\n\t<p>{ n } { p.Get() }</p>\n}\n"
	writeFiles(t, dir, map[string]string{"a/page.templ": page})
	var stderr bytes.Buffer
	generate := devGenerate(dir, &stderr)
	for range 2 {
		if err := generate(t.Context()); err != nil {
			t.Fatalf("%v\n%s", err, stderr.String())
		}
	}
	const one = "a: note: 1 key of URL state in 1 template is a render key: a link, a GET form or a history move that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one\n"
	if got := stderr.String(); got != one {
		t.Errorf("two rebuilds print %q, want %q", got, one)
	}
	stderr.Reset()
	writeFiles(t, dir, map[string]string{"a/page.templ": strings.Replace(page, "{ p.Get() }</p>", "</p>\n\t{{ m := p.Get() }}\n\t<i>{ m }</i>", 1)})
	if err := generate(t.Context()); err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	const two = "a: note: 2 keys of URL state in 1 template are render keys: a link, a GET form or a history move that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one\n"
	if got := stderr.String(); got != two {
		t.Errorf("the rebuild after a change prints %q, want %q", got, two)
	}
}

// The note is of what the run wrote: a package with render keys in a route
// tree that another package keeps unwritten gets none.
func TestRenderKeysNoteOnlyWritten(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	writeFiles(t, dir, map[string]string{
		"notes/notes.templ": "package notes\n\nimport . \"github.com/yspoof/templstack/rx\"\n\n//templstack:page\ntempl Notes() {\n\t{{ q := Query(ctx, \"q\", \"\") }}\n\t{{ n := q.Get() }}\n\t<p>{ n }</p>\n}\n",
		"posts/post.templ":  "package posts\n\n//templstack:page\ntempl Post(id int) {\n\t<p>{ missing }</p>\n}\n",
	})
	status, stderr := runIn(t, dir, "generate")
	if status != 1 || strings.Contains(stderr, "note:") || !strings.Contains(stderr, "undefined: missing") {
		t.Errorf("status %d, standard error %q; want 1, the error and no note", status, stderr)
	}
}

// templstack generate -mark generates again as templstack generate does
// once it marked the pages: the note is printed once, by that generation,
// after the marks.
func TestMarkRenderKeysNoteOnce(t *testing.T) {
	dir := universalCopy(t)
	writeFiles(t, dir, map[string]string{
		"keyed.templ": "package universal\n\nimport . \"github.com/yspoof/templstack/rx\"\n\n//templstack:page\ntempl Keyed() {\n\t{{ q := Query(ctx, \"q\", \"\") }}\n\t{{ n := q.Get() }}\n\t<p>{ n }</p>\n}\n",
	})
	status, stderr := runIn(t, dir, "generate", "-mark")
	_, after, _ := strings.Cut(stderr, "generating again\n")
	if status != 0 || strings.Count(stderr, ": note: ") != 1 || !strings.Contains(after, ".: note: 1 key of URL state in 1 template is a render key") {
		t.Errorf("status %d, standard error:\n%s", status, stderr)
	}
}

// The keys the generated code of a template file marks as render keys (the
// server's RenderKey around the Query or QueryFlag call, which the page's
// signal table carries as "render", and its view's $.query with true) are
// those templstack generate -explain lists for the file, and a page's view
// passes true for the keys its function's server code marks, in every tree
// and fixture of the repository: no render key goes unreported, none is
// reported that the page does not render again for, and the browser's
// render and the server's mark the same keys. The decision itself is
// pinned per shape by templgen's TestRenderKeyShapes.
func TestRenderKeysAsListed(t *testing.T) {
	c, _, results := repository(t)
	n := checkRenderKeysListed(t, "examples, internal/integration", results, c.gen.RenderKeys())
	for _, root := range fixtureAndGeneratorRoots(t) {
		if run := plainOf(root); run.failure == "" {
			n += checkRenderKeysListed(t, root, run.results, run.renderKeys)
		} else {
			t.Logf("%s: not generated alone: %.120s", root, run.failure)
		}
	}
	if n == 0 {
		t.Error("no render key compared")
	}
	t.Logf("%d render keys compared", n)
}

var (
	serverRenderKey = regexp.MustCompile(`\.RenderKey\((?:\w+\.)?(?:Query|QueryFlag)(?:\[[^\]]*\])?\([^,]+, "([^"]+)"`)
	viewRenderKey   = regexp.MustCompile(`\$\.query(?:Flag)?\(b, \("([^"]+)"\)[^;]*, true\);`)
)

// keysIn returns the keys re finds in text, sorted.
func keysIn(re *regexp.Regexp, text string) []string {
	var keys []string
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		keys = append(keys, m[1])
	}
	slices.Sort(keys)
	return keys
}

// checkViews reports each page view of src, a generated file, whose keys
// passed true (render keys) differ from those the server's code of the
// page's function marks.
func checkViews(t *testing.T, root, file string, src []byte) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, src, parser.SkipObjectResolution)
	if err != nil {
		t.Errorf("%s: %s: %v", root, file, err)
		return
	}
	server := map[string][]string{}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			server[fd.Name.Name] = keysIn(serverRenderKey, string(src[fd.Pos()-1:fd.End()-1]))
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); !ok || sel.Sel.Name != "RegisterView" {
			return true
		}
		name, _ := strconv.Unquote(call.Args[0].(*ast.BasicLit).Value)
		view, _ := strconv.Unquote(call.Args[1].(*ast.BasicLit).Value)
		page := name[strings.LastIndex(name, ".")+1:]
		if got, want := keysIn(viewRenderKey, view), server[page]; !slices.Equal(got, want) {
			t.Errorf("%s: %s: the view of %s renders again for %v, the server for %v", root, file, page, got, want)
		}
		return false
	})
}

// checkRenderKeysListed reports each generated file of results whose
// render keys differ from those listed for its template file in keys (by
// component, as templgen.Generator.RenderKeys gives them). It returns how
// many render keys the server's code marks.
func checkRenderKeysListed(t *testing.T, root string, results map[string]map[string][]byte, keys map[string][]templgen.RenderKey) (n int) {
	t.Helper()
	listed := map[string][]string{}
	for _, list := range keys {
		for _, k := range list {
			listed[k.File] = append(listed[k.File], k.Key)
		}
	}
	for dir, files := range results {
		for name, src := range files {
			base, ok := strings.CutSuffix(name, "_templ.go")
			if !ok {
				continue
			}
			file := filepath.Join(dir, base+".templ")
			want := slices.Sorted(slices.Values(listed[file]))
			delete(listed, file)
			server := keysIn(serverRenderKey, string(src))
			n += len(server)
			if !slices.Equal(server, want) {
				t.Errorf("%s: %s: render keys %v on the server, %v listed", root, file, server, want)
			}
			checkViews(t, root, file, src)
		}
	}
	for file, list := range listed {
		t.Errorf("%s: %s: render keys %v listed for no generated file", root, file, list)
	}
	return n
}
