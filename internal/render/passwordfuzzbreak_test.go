package render

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// The mutations of a generated page. Each returns the page changed at a place
// r draws, a copy, or nil where the page has no place for it.

type mutation func(r *rand.Rand, page []piece) []piece

// addedInput is a password input that a mutation adds.
const addedInput = `<input type="password" name="Added">`

// mayOmitEnd are the elements whose end tag may be left out.
var mayOmitEnd = strings.Fields("p li dt dd option")

// pick returns the index of a piece of page that ok takes, or -1.
func pick(r *rand.Rand, page []piece, ok func(p piece) bool) int {
	var places []int
	for i, p := range page {
		if ok(p) {
			places = append(places, i)
		}
	}
	if len(places) == 0 {
		return -1
	}
	return places[r.IntN(len(places))]
}

// mate returns the index of the end tag of the element page[i] starts, or of
// the start tag of the one it ends.
func mate(page []piece, i int) int {
	for j, p := range page {
		if j != i && p.id == page[i].id {
			return j
		}
	}
	panic("an element of one tag")
}

// with returns page with html before the piece at i, or at its end.
func with(page []piece, i int, html string) []piece {
	p := piece{text: html}
	if i < len(page) {
		p.at = page[i].at
	}
	if strings.Contains(html, addedInput) {
		p.password = "Added"
	}
	return slices.Insert(slices.Clone(page), i, p)
}

// without returns page without the piece at i.
func without(page []piece, i int) []piece {
	return slices.Delete(slices.Clone(page), i, i+1)
}

// adds is the mutation that writes one of html before a piece whose place ok
// takes.
func adds(ok func(at place) bool, html ...string) mutation {
	return func(r *rand.Rand, page []piece) []piece {
		i := pick(r, page, func(p piece) bool { return ok(p.at) })
		if i < 0 {
			return nil
		}
		return with(page, i, html[r.IntN(len(html))])
	}
}

// drops is the mutation that leaves out an end tag that ok takes.
func drops(ok func(p piece) bool) mutation {
	return func(r *rand.Rand, page []piece) []piece {
		i := pick(r, page, func(p piece) bool { return p.kind == shutPiece && ok(p) })
		if i < 0 {
			return nil
		}
		return without(page, i)
	}
}

// wraps is the mutation that puts a form, start tag to end tag, in one of
// tags.
func wraps(tags []string) mutation {
	return func(r *rand.Rand, page []piece) []piece {
		i := pick(r, page, func(p piece) bool { return p.kind == openPiece && p.tag == "form" && !p.at.template })
		if i < 0 {
			return nil
		}
		tag := tags[r.IntN(len(tags))]
		return with(with(page, mate(page, i)+1, "</"+tag+">"), i, "<"+tag+">")
	}
}

// ends returns the end tags of the elements names, each as one.
func ends(names string) []string {
	var out []string
	for _, name := range strings.Fields(names) {
		out = append(out, "</"+name+">")
	}
	return out
}

// hollow returns the elements names without content.
func hollow(names string) []string {
	var out []string
	for _, name := range strings.Fields(names) {
		out = append(out, "<"+name+"></"+name+">")
	}
	return out
}

func markup(at place) bool   { return !at.raw }
func inForm(at place) bool   { return at.form && !at.raw }
func inRegion(at place) bool { return (at.foreign || at.choice) && !at.raw }

// inNesting reports whether what stands at at has to close in order.
func inNesting(at place) bool { return (at.form || at.formats != "") && !at.template && !at.raw }
func inForeign(at place) bool { return at.foreign && !at.raw && !at.template }

// breaking are the mutations after which a browser may read the forms of the
// page otherwise than the scan does, each by a rule of the scan's own.
var breaking = map[string]mutation{
	// In a form, a formatting element, an svg or a math all closes in order.
	"an end tag left out in a form": drops(func(p piece) bool {
		return inForm(p.at) && p.tag != "form" && !(slices.Contains(mayOmitEnd, p.tag) && p.at.formats == "")
	}),
	"an end tag left out in an svg": drops(func(p piece) bool { return inForeign(p.at) && p.tag != "svg" && p.tag != "math" }),
	"a paragraph or an item left open in a format": drops(func(p piece) bool {
		return p.at.formats != "" && inNesting(p.at) && slices.Contains(mayOmitEnd, p.tag)
	}),
	"an end tag without its start tag in a form": adds(inForm, ends("div span section b a p li td table ul label br")...),
	"an end tag of no formatting element": adds(func(at place) bool {
		return !at.form && at.formats == "" && !at.foreign && !at.template && !at.raw
	}, ends(strings.Join(formatTags, " "))...),
	"a self-closing element of html":   adds(func(at place) bool { return inNesting(at) && !at.foreign }, "<div/>", "<span />", `<section class="x"/>`),
	"a slash in a value in an svg":     adds(inForeign, "<g a=b/>", "<path d=/>"),
	"an element of html in an svg":     adds(inForeign, "<div></div>", "<p></p>", "<br>", `<img src="/a">`, "<span></span>", "<table></table>"),
	"more open elements than it holds": adds(func(at place) bool { return inNesting(at) && !at.foreign }, strings.Repeat("<span>", maxOpen+1)+strings.Repeat("</span>", maxOpen+1)),
	"a formatting element in one of its name": func(r *rand.Rand, page []piece) []piece {
		i := pick(r, page, func(p piece) bool { return p.at.formats != "" && inNesting(p.at) })
		if i < 0 {
			return nil
		}
		open := strings.Fields(page[i].at.formats)
		return with(page, i, hollow(open[r.IntN(len(open))])[0])
	},
	"a form in a formatting element":     wraps(formatTags),
	"an element left open in a noscript": adds(func(at place) bool { return inForm(at) && !at.noscript }, "<noscript><div></noscript>", "<noscript></p></noscript>"),

	// Elements that leave a marker.
	"an object":              adds(markup, hollow("object applet marquee")...),
	"a cell in a template":   adds(func(at place) bool { return at.template && !at.raw }, hollow("td th caption")...),
	"a form in a form":       adds(inForm, `<form>`+addedInput+`</form>`, `<form data-ts-form="x"></form>`),
	"a form never closed":    drops(func(p piece) bool { return p.tag == "form" && !p.at.template }),
	"a form's end tag moved": movesFormEnd,

	// A form's tag, a template and the ends of texts in an svg, a math or a
	// select.
	"a form in a region":          wraps(strings.Fields("svg math select")),
	"a form's tags in a region":   adds(func(at place) bool { return inRegion(at) && !at.template }, `<form></form>`, `<form>`),
	"a form's end in a region":    adds(func(at place) bool { return inRegion(at) && at.form }, `</form>`),
	"a region left open":          leavesRegionOpen,
	"a template in a region":      adds(inRegion, "<template></template>"),
	"a cdata section":             adds(inRegion, "<![CDATA[x]]>", "<![CDATA[<p>]]>", "<![CDATA[</form>]]>"),
	"markup in an html point":     adds(func(at place) bool { return !at.raw && (at.parent == "desc" || at.parent == "mi") }, hollow("q")...),
	"markup in an svg's title":    adds(func(at place) bool { return at.foreign && at.raw }, "<q></q>", addedInput),
	"a script in a script's text": adds(markup, `<script><!--<script></script>`, `<script>x<!-- <SCRIPT </script>`),

	"a tag cut by the end of the page":  cuts,
	"raw texts deeper than it reads in": adds(markup, `<svg>`+strings.Repeat(`<style>`, maxMarkup+1)+`<p></svg>`+addedInput),
}

// movesFormEnd moves the end tag of a form across the tag before or after it,
// one of another element.
func movesFormEnd(r *rand.Rand, page []piece) []piece {
	i := pick(r, page, func(p piece) bool { return p.kind == shutPiece && p.tag == "form" && !p.at.template })
	if i < 0 {
		return nil
	}
	crosses := func(p piece) bool {
		return (p.kind == openPiece || p.kind == shutPiece) && !slices.Contains(mayOmitEnd, p.tag)
	}
	before := i - 1
	for before > 0 && page[before].kind == textPiece {
		before--
	}
	after := i + 1
	for after < len(page) && page[after].kind == textPiece {
		after++
	}
	back := page[before].tag != "form" && crosses(page[before])
	on := after < len(page) && crosses(page[after])
	moved := without(page, i)
	switch {
	case back && (!on || r.IntN(2) == 0):
		return slices.Insert(moved, before, page[i])
	case on:
		// The index of the piece after it, now without the end tag.
		return slices.Insert(moved, after, page[i])
	}
	return nil
}

// leavesRegionOpen writes the start tag of an svg, a math or a select before
// a form, self-closing or not.
func leavesRegionOpen(r *rand.Rand, page []piece) []piece {
	i := pick(r, page, func(p piece) bool { return p.kind == openPiece && p.tag == "form" && !p.at.template })
	if i < 0 {
		return nil
	}
	tags := []string{"<svg/>", "<math/>", "<select/>", "<svg>", "<math>", "<select>"}
	return with(page, i, tags[r.IntN(len(tags))])
}

// cuts ends the page in a tag.
func cuts(r *rand.Rand, page []piece) []piece {
	i := pick(r, page, func(p piece) bool { return p.kind != textPiece && !p.at.raw })
	if i < 0 {
		return nil
	}
	tag := page[i].write(r)
	least := len("<a")
	if page[i].kind == shutPiece {
		least = len("</a")
	}
	return append(slices.Clone(page[:i]), piece{text: tag[:least+r.IntN(len(tag)-least)]})
}

// nextTags and lastIn say where the end tag of an element may be left out:
// before the start tag of one of nextTags, and before the end tag of one of
// lastIn, as the HTML standard has them, of the elements the pages hold.
var (
	nextTags = map[string][]string{
		"p":      strings.Fields("article blockquote div dl form h2 hr ol p section table ul"),
		"li":     strings.Fields("li"),
		"dt":     strings.Fields("dt dd"),
		"dd":     strings.Fields("dd dt"),
		"option": strings.Fields("option optgroup"),
	}
	lastIn = map[string][]string{
		"p":      strings.Fields("article blockquote body div section form li dd td th template"),
		"li":     strings.Fields("ul ol"),
		"dd":     strings.Fields("dl"),
		"option": strings.Fields("select optgroup"),
	}
)

// omitsEnds leaves out half of the end tags that may be, and reports how many.
// In a formatting element, and of a paragraph in a noscript, the scan asks for
// each.
func omitsEnds(r *rand.Rand, page []piece) (out []piece, omitted int) {
	for i, p := range page {
		if p.kind == shutPiece && i+1 < len(page) && p.at.formats == "" && r.IntN(2) == 0 {
			next := page[i+1]
			tags := nextTags[p.tag]
			if next.kind == shutPiece {
				tags = lastIn[p.tag]
			}
			if next.kind != textPiece && slices.Contains(tags, next.tag) && !(p.tag == "p" && next.at.parent == "noscript") {
				omitted++
				continue
			}
		}
		out = append(out, p)
	}
	return out, omitted
}

// addsTexts writes comments, and text where the page may hold any, between
// the tags of page, and a doctype before it.
func addsTexts(r *rand.Rand, page []piece) []piece {
	var out []piece
	if r.IntN(2) == 0 {
		out = append(out, piece{text: "<!DOCTYPE html>"})
	}
	noText := strings.Fields("table tbody tr ul ol dl select optgroup svg g math html head")
	for _, p := range page {
		if !p.at.raw && r.IntN(6) == 0 {
			comments := []string{"<!-->", "<!--->", "<!--" + decoys[r.IntN(len(decoys))] + "-->", "<!--" + decoys[r.IntN(len(decoys))] + "--!>"}
			text := comments[r.IntN(len(comments))]
			if r.IntN(2) == 0 && !slices.Contains(noText, p.at.parent) {
				text = texts[r.IntN(len(texts))]
			}
			out = append(out, piece{text: text, at: p.at})
		}
		out = append(out, p)
	}
	return out
}
