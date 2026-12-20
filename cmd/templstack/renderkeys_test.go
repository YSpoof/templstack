package main

import (
	"bytes"
	"strings"
	"testing"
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
