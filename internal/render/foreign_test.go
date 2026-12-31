package render

import (
	"strings"
	"testing"
)

// foreignCases are a page's markup before and after a marker. Read tells
// whether the marker is a comment to a browser, placed whether the page's
// end tag of the body still is an end tag.
var foreignCases = []struct {
	name, before, after string
	read, placed        bool
}{
	// A "/>" closes an element of foreign content, whatever its name.
	{"no icon", ``, ``, true, true},
	{"svg title closed by a slash", `<svg><title/><path d="M0"/></svg>`, ``, true, true},
	{"svg style closed by a slash", `<svg><style/><path/></svg>`, ``, true, true},
	{"svg script closed by a slash", `<svg><script href="/a.js"/><path/></svg>`, ``, true, true},
	{"svg textarea closed by a slash", `<svg><textarea/><path/></svg>`, ``, true, true},
	{"svg template closed by a slash", `<svg><template/><path/></svg>`, ``, true, true},
	{"math title closed by a slash", `<math><title/><mi>x</mi></math>`, ``, true, true},
	{"math style closed by a slash", `<math><style/><mi>x</mi></math>`, ``, true, true},
	{"upper case", `<SVG><TITLE/><PATH/></SVG>`, ``, true, true},
	{"in a group", `<svg><g><title/></g><g><style/></g></svg>`, ``, true, true},
	{"two icons", `<svg><title/></svg><svg><style/></svg>`, ``, true, true},
	{"still in the svg", `<svg><title/>`, `</svg>`, true, true},
	// Its content is markup, no raw text.
	{"svg title with a less-than sign", `<svg><title>a < b</title></svg>`, ``, true, true},
	{"in an svg title", `<svg><title>`, `</title></svg>`, true, true},
	{"in an svg style", `<svg><style>`, `</style></svg>`, true, true},
	{"in an svg template", `<svg><template>`, `</template></svg>`, true, true},
	{"in a CDATA section", `<svg><style><![CDATA[a > b{} `, `]]></style></svg>`, false, true},
	{"after a CDATA section", `<svg><style><![CDATA[a > b{} <!-- ]]></style></svg>`, ``, true, true},
	{"after a CDATA section in a title", `<svg><title><![CDATA[a > <!-- ]]></title></svg>`, ``, true, true},
	{"a svg script's end tag in a string", `<svg><script>"<path/>"</script></svg>`, ``, true, true},
	// HTML again in the elements that hold it.
	{"a textarea in a foreignObject", `<svg><foreignObject><textarea>`, `</textarea></foreignObject></svg>`, false, true},
	{"a textarea closed by a slash in a foreignObject", `<svg><foreignObject><textarea/>`, `</textarea></foreignObject></svg>`, false, true},
	{"after a foreignObject", `<svg><foreignObject><div><textarea></svg></textarea></div></foreignObject><title/></svg>`, ``, true, true},
	{"a link in a foreignObject in one", `<svg><a><foreignObject><a>x</a><style>`, `</style></foreignObject></a></svg>`, false, true},
	{"a style in a desc", `<svg><desc><style>`, `</style></desc></svg>`, false, true},
	{"a style in an svg title", `<svg><title><style>`, `</style></title></svg>`, false, true},
	{"a style in a math title", `<math><title><style>`, `</style></title></math>`, true, true},
	{"a style in an mi", `<math><mi><style>`, `</style></mi></math>`, false, true},
	{"a style in an annotation of HTML", `<math><annotation-xml encoding="Text/HTML"><style>`, `</style></annotation-xml></math>`, false, true},
	{"a style in another annotation", `<math><annotation-xml encoding="MathML-Content"><style>`, `</style></annotation-xml></math>`, true, true},
	{"an svg in a foreignObject", `<svg><foreignObject><p><svg><title/></svg><style>`, `</style></foreignObject></svg>`, false, true},
	{"a foreignObject closed by a slash", `<svg><foreignObject/><style>`, `</style></svg>`, true, true},
	// What ends foreign content.
	{"an svg closed by a slash", `<svg/><style>`, `</style>`, false, true},
	{"a slash in a value", `<svg class=a/><style>`, `</style></svg>`, true, true},
	{"an svg never closed before html", `<svg><p>x</p><style>`, `</style>`, false, true},
	{"an svg closed by an element around", `<section><svg><g></section><style>`, `</style>`, false, true},
	{"an svg closed by a template around", `<template><svg></template><style>`, `</style>`, false, true},
	{"an end tag of nothing open", `<svg><path/></path><title/></svg>`, ``, true, true},
	{"a font of an svg", `<svg><font horiz-adv-x="9"><style>`, `</style></font></svg>`, true, true},
	{"a font of html", `<svg><font color="red"><style>`, `</style></font>`, false, true},
	{"an svg closed by another heading's end tag", `<h1><svg></h2><style>`, `</style>`, false, true},
	{"an svg closed by an implied tbody's end tag", `<table><tr><td><svg></tbody><style>`, `</style></table>`, false, true},
	{"an svg closed by an implied tr's end tag", `<table><td><svg></tr><style>`, `</style></table>`, false, true},
	{"a table's end tag without a table", `<svg></tbody><title/></svg>`, ``, true, true},
	{"an svg in an annotation", `<math><annotation-xml><svg><foreignObject><textarea>`, `</textarea></foreignObject></svg></annotation-xml></math>`, false, true},
	// "<![CDATA[" in an HTML element is a comment up to the first ">".
	{"no CDATA section in HTML in a desc", `<svg><desc><p><![CDATA[x></p></desc></svg>`, ``, true, true},
	{"no CDATA section in HTML in an mi", `<math><mi><b><![CDATA[x></b></mi></math>`, ``, true, true},
	{"a CDATA section after HTML in a desc", `<svg><desc><p>x<br></p><![CDATA[a > <!-- ]]></desc></svg>`, ``, true, true},
	{"a CDATA section in a foreignObject", `<svg><foreignObject><![CDATA[a > <!-- ]]></foreignObject></svg>`, ``, true, true},
	// Deeper than the cut follows all is text up to the svg's end tag.
	{"deeper than maxOpen", `<svg>` + strings.Repeat(`<g>`, maxOpen-1) + `<foreignObject><textarea>`, `</textarea></svg>`, false, true},
	{"after an svg deeper than maxOpen", `<svg>` + strings.Repeat(`<circle>`, maxOpen+9) + `<title/></svg>`, ``, true, true},
	// HTML content: the slash is nothing, raw text runs to the end tag.
	{"html title with a slash", `<title/>`, ``, false, false},
	{"html style with a slash, closed", `<style/>`, `</style>`, false, true},
	{"html title after an icon", `<svg><title/></svg><title/>`, ``, false, false},
}

// TestForeignContent: in an svg or a math the elements of raw text are
// elements as any other to a browser: every reader finds the marker after an
// icon, and PlaceTable the body's end tag, as without the icon.
func TestForeignContent(t *testing.T) {
	const table, end = "<!--ts= T {}-->", "</body></html>"
	const shard = `<!--ts# T note 1 []--><!--/ts# T-->`
	for _, c := range foreignCases {
		t.Run(c.name, func(t *testing.T) {
			page := "<html><body><div>" + c.before + shard + c.after + "</div>"
			want := page + table + end
			if !c.placed {
				want = page + end + table
			}
			if got := string(PlaceTable([]byte(page+end), table)); got != want {
				t.Errorf("PlaceTable:\n got %s\nwant %s", got, want)
			}
			if got := len(ShardStarts(page+end, "T")) == 1; got != c.read {
				t.Errorf("ShardStarts reads the marker: %v, want %v in\n%s", got, c.read, page)
			}
			var joined strings.Builder
			for seg := range segments(page + end) {
				joined.WriteString(seg.raw)
			}
			if joined.String() != page+end {
				t.Errorf("segments join to\n%s", joined.String())
			}
		})
	}
}

// Elements of an svg never closed, and as many end tags of nothing open, are
// cut in time linear in the page.
func TestForeignContentDeep(t *testing.T) {
	page := func(n int) []byte {
		return []byte("<svg>" + strings.Repeat("<g>", n) + strings.Repeat("</path>", n) + "</svg><title></body></title></body>")
	}
	linear(t, "elements never closed", 1<<13, func(n int) func() {
		page := page(n)
		return func() { PlaceTable(page, "<!--ts= T {}-->") }
	})
	got := string(PlaceTable(page(1<<17), "<!--ts= T {}-->"))
	if !strings.HasSuffix(got, "</title><!--ts= T {}--></body>") {
		t.Errorf("the table is not before the end tag: %s", got[len(got)-60:])
	}
}
