package templgen

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A page signal written where it is used (Query, QueryFlag, a storage
// signal, Snapshot), outside every block, is declared by the page's view
// before the expression, as {{ x := Query(...) }} declares it, and the
// expression reads that declaration (two calls of one key are refused at
// generation: testdata/keytwice). Given to a helper or to a struct's field, it stops as the
// declared signal does there; inside a block it stops as a declaration
// does; where Go evaluates it only on some paths it stops with the way
// out. A read in a statement is a render key on the server and in the
// view alike. testdata/inlinequery/inlinequery.golden lists each page's
// views and stops.
func TestInlinePageSignals(t *testing.T) {
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/inlinequery."
	views := NewRun()
	files, _ := generateIn(t, views, "testdata/inlinequery")
	src := string(files["page_templ.go"])
	_, src, _ = strings.Cut(src, "func Inline()")
	src, _, _ = strings.Cut(src, "func Helper()")
	server := regexp.MustCompile(`templstackref\.RenderKey\((?:Query|QueryFlag)\(ctx, "(\w+)"`).FindAllStringSubmatch(src, -1)
	view := regexp.MustCompile(`\$\.query(?:Flag)?\(b, \("(\w+)"\)[^;]*, true\);`).FindAllStringSubmatch(views.views[pkg+"Inline"].source, -1)
	if len(server) != 1 || len(view) != 1 || server[0][1] != "q" || view[0][1] != "q" {
		t.Errorf("render keys: server %v, view %v; want q in both", server, view)
	}
	inlineGolden(t, views, "inlinequery")
}

// Where Go evaluates an inline page signal not exactly once at its place
// (an else if's condition, a case, a loop's condition or body, an if's
// body, a component's children) it stops; where once (a switch's tag, a
// range's operand, a default, If's arguments) it is declared:
// testdata/inlinequerypos/inlinequerypos.golden.
func TestInlinePageSignalPositions(t *testing.T) {
	views := NewRun()
	generateIn(t, views, "testdata/inlinequerypos")
	inlineGolden(t, views, "inlinequerypos")
}

// Positions where the page evaluates an inline page signal once (a static
// if's first condition, a conditional attribute's condition, a shard's
// arguments, a component value, a class's templ.KV, a spread literal's
// value, an int range, templ.Raw) are
// declared; an if's and a switch's initial statement, an else body, a case
// body, a conditional attribute's Then and Else and a shard's fallback
// stop: testdata/inlinequerymore/inlinequerymore.golden. A direct text
// read and a reactive attribute's value (a bool attribute, a ui.Head
// child's attribute, a conditional attribute's value) are refused at
// generation, as before: testdata/inlinequerytext.
func TestInlinePageSignalMorePositions(t *testing.T) {
	views := NewRun()
	generateIn(t, views, "testdata/inlinequerymore")
	inlineGolden(t, views, "inlinequerymore")
	const want = "page.templ:14:7: calling Query is not supported in a reactive expression\n" +
		"page.templ:21:22: calling QueryFlag is not supported in a reactive expression\n" +
		"page.templ:29:38: calling Query is not supported in a reactive expression\n" +
		"page.templ:42:16: calling Query is not supported in a reactive expression\n" +
		"page.templ:44:16: calling Query is not supported in a reactive expression\n"
	if got := errorLines(t, "testdata/inlinequerytext"); got != want {
		t.Errorf("direct text: got %q, want %q", got, want)
	}
}

// inlineGolden compares the views and stops of the pages of testdata/dir,
// which views generated, with testdata/dir/dir.golden.
func inlineGolden(t *testing.T, views *Generator, dir string) {
	t.Helper()
	pkg := "github.com/yspoof/templstack/internal/templgen/testdata/" + dir + "."
	stops := NewRun()
	stops.CollectStops()
	generateIn(t, stops, "testdata/"+dir)
	verdicts := views.Verdicts()
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(verdicts)) {
		name := strings.TrimPrefix(key, pkg)
		if v := verdicts[key]; v.Stop != "" {
			b.WriteString("== " + name + ": " + v.Stop + "\n")
			for _, s := range stops.Stops(key) {
				b.WriteString("  " + s.Class + " " + s.Text + " (at " + filepath.Base(s.File) + ":" + strconv.Itoa(s.Line) + ")\n")
			}
			continue
		}
		b.WriteString("== " + name + ": view\n")
		for line := range strings.SplitSeq(views.views[key].source, "\n") {
			if strings.Contains(line, "v_") {
				b.WriteString("  " + strings.TrimSpace(line) + "\n")
			}
		}
	}
	golden(t, "testdata/"+dir+"/"+dir+".golden", b.String())
}
