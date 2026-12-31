package render

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// PlaceTable puts the table before the first end tag of the body or the
// document that a browser with scripting on parses as one, else at the end;
// raw text, comments (also those "<!-->", "<!--->" and "--!>" end),
// attribute values and templates hold no end tag, and nothing after a
// plaintext start tag is one. Raw text ends at its element's end tag only:
// "</stylex" is text.
func TestPlaceTable(t *testing.T) {
	const tbl = "<!--ts= T {}-->"
	for _, c := range []struct{ name, page, want string }{
		{"body", `<html><body><p>x</p></body></html>`, `<html><body><p>x</p>` + tbl + `</body></html>`},
		{"upper case", `<BODY><p>x</p></BODY ></HTML>`, `<BODY><p>x</p>` + tbl + `</BODY ></HTML>`},
		{"script", `<body><script>"</body>"</script></body>`, `<body><script>"</body>"</script>` + tbl + `</body>`},
		{"script after the end tag", `<body></body><script>"</body>"</script>`, `<body>` + tbl + `</body><script>"</body>"</script>`},
		{"style", `<body><style>/*</body>*/</style></body>`, `<body><style>/*</body>*/</style>` + tbl + `</body>`},
		{"textarea", `<body><textarea></body></textarea></body>`, `<body><textarea></body></textarea>` + tbl + `</body>`},
		{"title", `<body><title></body></title></body>`, `<body><title></body></title>` + tbl + `</body>`},
		{"noscript", `<body><noscript></body></noscript></body>`, `<body><noscript></body></noscript>` + tbl + `</body>`},
		{"xmp", `<body><xmp></body></xmp></body>`, `<body><xmp></body></xmp>` + tbl + `</body>`},
		{"iframe", `<body><iframe></body></iframe></body>`, `<body><iframe></body></iframe>` + tbl + `</body>`},
		{"noembed", `<body><noembed></body></noembed></body>`, `<body><noembed></body></noembed>` + tbl + `</body>`},
		{"noframes", `<body><noframes></body></noframes></body>`, `<body><noframes></body></noframes>` + tbl + `</body>`},
		{"comment", `<body><!-- </body> --></body>`, `<body><!-- </body> -->` + tbl + `</body>`},
		{"attribute value", `<body><p title="</body>">x</p></body>`, `<body><p title="</body>">x</p>` + tbl + `</body>`},
		{"unclosed element", `<body><div><p>x</body></html>`, `<body><div><p>x` + tbl + `</body></html>`},
		{"content after it", `<body><p>x</p></body>` + "\n<p>late</p>", `<body><p>x</p>` + tbl + `</body>` + "\n<p>late</p>"},
		{"two end tags", `<body></body><p>y</p></body>`, `<body>` + tbl + `</body><p>y</p></body>`},
		{"two end tags in a row", `<body><p>x</p></body></body>`, `<body><p>x</p>` + tbl + `</body></body>`},
		{"empty comment", `<body><p>x</p><!--></body></html>`, `<body><p>x</p><!-->` + tbl + `</body></html>`},
		{"empty comment with a dash", `<body><p>x</p><!---></body></html>`, `<body><p>x</p><!--->` + tbl + `</body></html>`},
		{"comment ended by --!>", `<body><!-- x --!></body></html>`, `<body><!-- x --!>` + tbl + `</body></html>`},
		{"template", `<body><template></body></template></body>`, `<body><template></body></template>` + tbl + `</body>`},
		{"html end tag first", `<body><p>x</p></html></body>`, `<body><p>x</p>` + tbl + `</html></body>`},
		{"no body end tag", `<html><body><p>x</p></html>`, `<html><body><p>x</p>` + tbl + `</html>`},
		{"neither", `<p>x</p>`, `<p>x</p>` + tbl},
		{"plaintext", `<body><plaintext></body></html>`, `<body><plaintext></body></html>` + tbl},
		{"plaintext after the end tag", `<body></body><plaintext></body>`, `<body>` + tbl + `</body><plaintext></body>`},
		{"comment not closed", `<body><!-- </body>`, `<body><!-- </body>` + tbl},
		{"unclosed raw text", `<body><script>x</body>`, `<body><script>x</body>` + tbl},
		{"raw text, end tag of a longer name", `<body><style>a</stylex></body></style></body>`, `<body><style>a</stylex></body></style>` + tbl + `</body>`},
		{"textarea, end tag of a longer name", `<body><textarea></TEXTAREAS></body></textarea ></body>`, `<body><textarea></TEXTAREAS></body></textarea >` + tbl + `</body>`},
		{"raw text, end tag with a slash", `<body><title></title/></body>`, `<body><title></title/>` + tbl + `</body>`},
		{"declaration", `<body><!x </body><p>x</p></body>`, `<body><!x </body><p>x</p>` + tbl + `</body>`},
		{"a control byte in the end tag's name", "<body><p>x</p></body\x0b><p>y</p></body>", "<body><p>x</p></body\x0b><p>y</p>" + tbl + "</body>"},
		{"a control byte in a raw text element's name", "<body><title\x01></body><title></body></title>", "<body><title\x01>" + tbl + "</body><title></body></title>"},
		{"raw text, end tag cut", `<body><xmp></body></xmp`, `<body><xmp></body></xmp` + tbl},
	} {
		if got := string(PlaceTable([]byte(c.page), tbl)); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
	if got := string(PlaceTable([]byte(`<body></body>`), "")); got != `<body></body>` {
		t.Errorf("no table: %s", got)
	}
}

// A page of many comments that "--!>" ends, with no "-->" after them, is
// placed in time linear in its size: each comment's end was searched for
// through the rest of the page, 9 seconds for 1<<17 of them, 1.2 MB.
func TestPlaceTableManyComments(t *testing.T) {
	page := func(n int) []byte { return []byte("<body>" + strings.Repeat("<!-- --!>", n) + "</body>") }
	linear(t, "comments", 1<<12, func(n int) func() {
		page := page(n)
		return func() { PlaceTable(page, "<!--ts= T {}-->") }
	})
	got := string(PlaceTable(page(1<<17), "<!--ts= T {}-->"))
	if !strings.HasSuffix(got, "--!><!--ts= T {}--></body>") {
		t.Errorf("the table is not before the end tag: %s", got[len(got)-60:])
	}
	// The first of the two ends counts, whichever it is.
	for text, want := range map[string]string{
		"<!-- a --> b --!>": " a ", "<!-- a --!> b -->": " a ", "<!----->": "-", "<!----!>": "", "<!-- a -- b - -> --!-->": " a -- b - -> --!",
		"<!-- a --": "", "<!-- a --!": "", "<!--->x-->": "", "<!-- - -- ! > -->": " - -- ! > ",
	} {
		data, _, closed := CommentAt(text)
		if data != want || closed != strings.HasSuffix(text, ">") {
			t.Errorf("%s: %q %v, want %q", text, data, closed, want)
		}
	}
}

// PlaceTable copies the page and writes the result, and allocates nothing
// per tag: the marker tokens in tags are upper case, and lowering a whole
// tag to read its name copied every tag that holds one.
func TestPlaceTableAllocations(t *testing.T) {
	row := `<tr id="r" data-ts-ab.0="ABCDEFGHIJKLMNOPQRSTUVWXYZ c sel [[0],&#34;1&#34;]"><td>x</td><td>y</td></tr>`
	page := []byte("<html><body><table>" + strings.Repeat(row, 1000) + "</table></body></html>")
	if n := testing.AllocsPerRun(5, func() { PlaceTable(page, "<!--ts= T {}-->") }); n > 4 {
		t.Errorf("%v allocations for 1000 rows", n)
	}
}

// tagNameBefore is tagName as it was before it lowered the name only: it
// lowered the whole text, then cut the name. TestTagName compares the two.
func tagNameBefore(text string) string {
	name := lowerASCII(text)
	if k := strings.IndexFunc(name, func(r rune) bool { return r == '>' || r == '/' || r < 0x80 && isSpaceByte(byte(r)) }); k >= 0 {
		name = name[:k]
	}
	return name
}

// tagName cuts and lowers a name as the HTML parser does: only white space,
// "/" and ">" end it, a control byte is part of it, and only A to Z are
// lowered. It gives the name that lowering the whole text gave, also for
// ill-formed UTF-8.
func TestTagName(t *testing.T) {
	for text, want := range map[string]string{
		"TITLE\tx": "title", "p\n>": "p", "p\fa": "p", "p\r": "p", "Br/>": "br", "p>x": "p", "form": "form", "a=b\"<c d": "a=b\"<c",
		"form\x0b>": "form\x0b", "title\x01": "title\x01", "p\x00 a": "p\x00", "T\u0130TLE>": "t\u0130tle", "lin\u212a>": "lin\u212a",
	} {
		if got := tagName(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
	parts := []string{"a", "Z", "div", "TEMPLATE", "Body", ">", "/", " ", "\t", "\n", "\x00", "\x0b", "=", `"`, "!",
		"\u0130", "\u212a", "\u1e9e", "\u00c9", "\u2028", "\xff", "\xe2\x82", "\xc3", "\uffff"}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		var b strings.Builder
		for range rng.IntN(8) {
			b.WriteString(parts[rng.IntN(len(parts))])
		}
		if text := b.String(); tagName(text) != tagNameBefore(text) {
			t.Fatalf("%q: %q, before %q", text, tagName(text), tagNameBefore(text))
		}
	}
}
