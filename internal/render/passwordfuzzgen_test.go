package render

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// The generator of the pages TestScan... and FuzzPasswordScan read: valid,
// closed in order, each password input with the form it stands in as the
// generator placed it. It uses nothing of the scan.

// The kinds of a piece.
const (
	textPiece  = iota // text, a comment, a snippet: as written
	openPiece         // a start tag
	shutPiece         // an end tag
	voidPiece         // the tag of a void element
	slashPiece        // a start tag that has to end in "/>": in an svg or a math
)

// piece is a tag of a page, or what stands between two.
type piece struct {
	kind  int
	id    int // the same for the start and the end tag of an element
	tag   string
	attrs []attr
	text  string // of a textPiece
	at    place  // the place before the piece
	// password is the name of the password input the piece is, "" for none,
	// owner the marked form it counts for, "" for every form.
	password, owner string
}

// attr is an attribute; fold is set where the case of the value is free, and
// last where another of its name comes before.
type attr struct {
	name, value string
	bare        bool // without a value
	fold, last  bool
}

// place is where a piece stands.
type place struct {
	parent   string // the element around, "" for none
	owner    string // the marked form around, "" for none
	form     bool   // in a form, and in no template in it
	template bool
	noscript bool
	foreign  bool   // in an svg or a math
	choice   bool   // in a select
	raw      bool   // in a raw text element
	phrasing bool   // where no block may stand
	control  bool   // in a label or a button
	formats  string // the formatting elements around, each after a space
}

// scanFormNames are the forms of the pages.
var scanFormNames = []string{"f", "g", "h", "k"}

// scanFields is the input of each of them: N0 to N15 are the inputs of a page,
// Decoy the name of what is no password input, Added that of an input a
// mutation adds.
type scanFields struct {
	N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, N10, N11, N12, N13, N14, N15, Decoy, Added string
}

const scanNames = 16

// decoys are texts of a comment and of a raw text element.
var decoys = []string{`x`, `<form>`, `</form>`, `<input type="password" name="Decoy">`, `<form data-ts-form="`, `a < b > c`, `</div></p>`, `it's "é"`, `<svg><b>`}

// texts are texts between two elements.
var texts = []string{"x", "a < b & c", "&lt;form&gt;", `é " ' > =`, "1<2", "\n"}

// rawTags and formatTags are the raw text elements and the formatting elements
// of a page.
var (
	rawTags    = strings.Fields("textarea title style script iframe")
	formatTags = strings.Fields("a b code em font i nobr small strong u")
)

type pageGenerator struct {
	*rand.Rand
	token  string
	pieces []piece
	ids    int
	names  int
}

// generatePage returns page n of seed: some of the elements a page holds, and
// one marked form with a password input at least.
func generatePage(seed, n uint64, token string) []piece {
	g := &pageGenerator{Rand: rand.New(rand.NewPCG(seed, n)), token: token}
	var top place
	if g.IntN(2) == 0 {
		g.element("html", nil, top, func(at place) {
			g.element("head", nil, at, func(at place) {
				g.void("meta", at, attr{name: "charset", value: "utf-8"})
				g.raw("title", at)
				g.raw("style", at)
			})
			g.element("body", nil, at, g.body)
		})
	} else {
		g.body(top)
	}
	return g.pieces
}

func (g *pageGenerator) body(at place) {
	for range 1 + g.IntN(4) {
		g.child(at, 4)
	}
	g.markedForm(at, 3)
	for range g.IntN(3) {
		g.child(at, 3)
	}
}

func (g *pageGenerator) one(of string) string {
	words := strings.Fields(of)
	return words[g.IntN(len(words))]
}

func (g *pageGenerator) add(p piece) { g.pieces = append(g.pieces, p) }

func (g *pageGenerator) text(at place, text string) { g.add(piece{text: text, at: at}) }

func (g *pageGenerator) void(tag string, at place, attrs ...attr) {
	g.add(piece{kind: voidPiece, tag: tag, attrs: attrs, at: at})
}

// inside returns the place in an element tag at at.
func inside(at place, tag string) place {
	in := at
	in.parent = tag
	switch tag {
	case "template":
		// Nothing around counts for its content but the noscript.
		in = place{parent: tag, template: true, noscript: at.noscript}
	case "noscript":
		in.noscript = true
	case "svg", "math":
		in.foreign = true
	case "select":
		in.choice = true
	case "p", "h2", "span":
		in.phrasing = true
	case "label", "button":
		in.phrasing, in.control = true, true
	}
	if slices.Contains(rawTags, tag) {
		in.raw = true
	}
	if slices.Contains(formatTags, tag) {
		in.formats += " " + tag
	}
	return in
}

// element adds the element tag around what content adds.
func (g *pageGenerator) element(tag string, attrs []attr, at place, content func(place)) {
	g.elementOf(tag, attrs, at, inside(at, tag), content)
}

func (g *pageGenerator) elementOf(tag string, attrs []attr, at, in place, content func(place)) {
	g.ids++
	id := g.ids
	g.add(piece{kind: openPiece, id: id, tag: tag, attrs: attrs, at: at})
	content(in)
	g.add(piece{kind: shutPiece, id: id, tag: tag, at: in})
}

// raw adds a raw text element; in an svg its text holds no markup.
func (g *pageGenerator) raw(tag string, at place) {
	var attrs []attr
	if tag == "textarea" {
		attrs = []attr{{name: "name", value: "Decoy"}}
	}
	text := "x"
	if !at.foreign {
		text = decoys[g.IntN(len(decoys))]
	}
	g.element(tag, attrs, at, func(in place) { g.text(in, text) })
}

func (g *pageGenerator) flow(at place, depth int) {
	for range g.IntN(4) {
		g.child(at, depth-1)
	}
}

// child adds one element, text or comment that may stand at at.
func (g *pageGenerator) child(at place, depth int) {
	kinds := "text text comment input input input input void raw select icon formula nothing"
	if depth > 0 {
		kinds += " span format format format template"
		if !at.noscript {
			kinds += " noscript"
		}
		if !at.control {
			kinds += " control"
		}
		if !at.phrasing {
			kinds += " block block paragraph paragraph heading list terms"
			if !at.template {
				// A cell in a template is in doubt.
				kinds += " table"
			}
			if !at.form && at.formats == "" {
				kinds += " form form form form"
			}
		}
	}
	content := func(in place) { g.flow(in, depth) }
	switch kind := g.one(kinds); kind {
	case "text":
		g.text(at, texts[g.IntN(len(texts))])
	case "comment":
		g.comment(at)
	case "input":
		g.input(at)
	case "void":
		if at.phrasing {
			g.void(g.one("br img wbr"), at)
		} else {
			g.void(g.one("br hr img"), at, attr{name: "class", value: "a > b"})
		}
	case "raw":
		g.raw(rawTags[g.IntN(len(rawTags))], at)
	case "select":
		g.choices(at)
	case "icon":
		g.icon(at)
	case "formula":
		g.element("math", nil, at, func(in place) {
			g.element("mi", nil, in, func(in place) { g.text(in, "x") })
			g.add(piece{kind: slashPiece, tag: "mspace", at: in})
		})
	case "span":
		g.element("span", nil, at, content)
	case "format":
		tag := formatTags[g.IntN(len(formatTags))]
		if !slices.Contains(strings.Fields(at.formats), tag) {
			g.element(tag, []attr{{name: "class", value: "x"}}, at, content)
		}
	case "template", "noscript":
		g.element(kind, nil, at, content)
	case "control":
		g.element(g.one("label button"), []attr{{name: "type", value: "password"}, {name: "name", value: "Decoy"}}, at, content)
	case "block":
		g.element(g.one("div div section blockquote article"), nil, at, content)
	case "paragraph", "heading":
		g.element(g.one("p p p h2"), nil, at, content)
	case "list":
		g.element(g.one("ul ol"), nil, at, func(in place) {
			for range 1 + g.IntN(3) {
				g.element("li", nil, in, content)
			}
		})
	case "terms":
		g.element("dl", nil, at, func(in place) {
			for range 1 + g.IntN(2) {
				g.element("dt", nil, in, func(in place) { g.text(in, "x") })
				g.element("dd", nil, in, content)
			}
		})
	case "table":
		g.table(at, depth)
	case "form":
		if g.IntN(4) > 0 {
			g.markedForm(at, depth)
			return
		}
		var attrs []attr
		if g.IntN(2) == 0 {
			attrs = []attr{{name: "data-ts-form", value: `OTHER ["g"]`}}
		}
		g.form(at, attrs, "", depth)
	}
}

func (g *pageGenerator) comment(at place) {
	g.text(at, "<!-- "+decoys[g.IntN(len(decoys))]+" -->")
}

// markedForm adds a form with a marker and a password input.
func (g *pageGenerator) markedForm(at place, depth int) {
	name := scanFormNames[g.IntN(len(scanFormNames))]
	marker := g.token + ` ["` + name + `"]`
	if g.IntN(3) == 0 {
		marker = g.token + ` ["` + name + `",0,"k"]`
	}
	g.form(at, []attr{{name: "method", value: "post"}, {name: "data-ts-form", value: marker}}, name, depth)
}

func (g *pageGenerator) form(at place, attrs []attr, owner string, depth int) {
	in := inside(at, "form")
	// Whatever a form in a template is made into, its inputs count for every
	// form.
	if !in.template {
		in.form, in.owner = true, owner
	}
	g.elementOf("form", attrs, at, in, func(in place) {
		g.flow(in, depth)
		g.password(in)
		g.flow(in, depth)
	})
}

// input adds an input, one in two a password's.
func (g *pageGenerator) input(at place) {
	switch g.IntN(8) {
	case 0:
		g.void("input", at, attr{name: "type", value: "text", fold: true}, attr{name: "name", value: "Decoy"}, attr{name: "type", value: "password", last: true})
	case 1:
		g.void("input", at, attr{name: "name", value: "Decoy"}, attr{name: "data-x", value: `<input type="password" name="Decoy">`})
	case 2, 3:
		g.void("input", at, attr{name: "type", value: g.one("text email hidden checkbox passwords"), fold: true}, attr{name: "name", value: "Decoy"}, attr{name: "required", bare: true})
	default:
		g.password(at)
	}
}

func (g *pageGenerator) password(at place) {
	name := "N" + strconv.Itoa(g.names%scanNames)
	g.names++
	attrs := []attr{{name: "type", value: "password", fold: true}, {name: "name", value: name}}
	owner := at.owner
	switch g.IntN(10) {
	case 0:
		attrs, owner = append(attrs, attr{name: "form", value: "x"}), ""
	case 1:
		attrs = append(attrs, attr{name: "type", value: "text", last: true}, attr{name: "name", value: "Decoy", last: true})
	case 2:
		attrs = append(attrs, attr{name: "placeholder", value: `a > "b"`}, attr{name: "required", bare: true})
	case 3:
		attrs = append(attrs, attr{name: "data-form", value: "</form>"}, attr{name: "class", value: "it's"})
	case 4:
		// A name of its own, which takes no value from what follows.
		attrs = append(attrs, attr{name: "=", bare: true})
	}
	g.add(piece{kind: voidPiece, tag: "input", attrs: attrs, at: at, password: name, owner: owner})
}

// choices adds a select, closed.
func (g *pageGenerator) choices(at place) {
	option := func(in place) {
		for range 1 + g.IntN(2) {
			g.element("option", nil, in, func(in place) { g.text(in, "x") })
		}
	}
	g.element("select", []attr{{name: "name", value: "Decoy"}}, at, func(in place) {
		option(in)
		if g.IntN(2) == 0 {
			g.element("optgroup", nil, in, option)
		}
	})
}

// icon adds an svg whose elements are all closed.
func (g *pageGenerator) icon(at place) {
	path := func(in place) {
		g.add(piece{kind: slashPiece, tag: g.one("path circle use"), attrs: []attr{{name: "d", value: "M0 0"}}, at: in})
	}
	g.element("svg", []attr{{name: "class", value: "i"}}, at, func(in place) {
		if g.IntN(2) == 0 {
			g.raw("title", in)
		}
		if g.IntN(3) == 0 {
			g.element("desc", nil, in, func(in place) { g.text(in, "x") })
		}
		g.element("g", nil, in, func(in place) {
			path(in)
			if g.IntN(3) == 0 {
				g.comment(in)
			}
		})
		if g.IntN(3) == 0 {
			g.raw("style", in)
		}
		path(in)
	})
}

func (g *pageGenerator) table(at place, depth int) {
	rows := func(in place) {
		for range 1 + g.IntN(2) {
			g.element("tr", nil, in, func(in place) {
				for range 1 + g.IntN(2) {
					g.element(g.one("td td th"), nil, in, func(in place) { g.flow(in, depth) })
				}
			})
		}
	}
	g.element("table", nil, at, func(in place) {
		if g.IntN(4) == 0 {
			g.element("caption", nil, in, func(in place) { g.text(in, "x") })
		}
		if g.IntN(2) == 0 {
			g.element("tbody", nil, in, rows)
		} else {
			rows(in)
		}
	})
}

// write returns page as HTML, its tags spelled as r draws: the case, the
// order of the attributes, their quotes and the white space.
func write(r *rand.Rand, page []piece) string {
	var b strings.Builder
	for _, p := range page {
		b.WriteString(p.write(r))
	}
	return b.String()
}

func (p piece) write(r *rand.Rand) string {
	draw := func(of ...string) string { return of[r.IntN(len(of))] }
	letters := func(s string) string {
		switch r.IntN(6) {
		case 0:
			return strings.ToUpper(s)
		case 1:
			return strings.ToUpper(s[:1]) + s[1:]
		}
		return s
	}
	switch p.kind {
	case textPiece:
		return p.text
	case shutPiece:
		return "</" + letters(p.tag) + draw("", "", "", " ", "\n") + ">"
	}
	attrs := slices.Clone(p.attrs)
	free := len(attrs)
	if i := slices.IndexFunc(attrs, func(a attr) bool { return a.last }); i >= 0 {
		free = i
	}
	r.Shuffle(free, func(i, j int) { attrs[i], attrs[j] = attrs[j], attrs[i] })
	out := "<" + letters(p.tag)
	open := false // the last value has no quote that ends it
	for i, a := range attrs {
		if i > 0 && !open && r.IntN(8) == 0 {
			out += draw("", "/")
		} else {
			out += draw(" ", " ", " ", "\n", "\t ", " / ", "\f")
		}
		out += letters(a.name)
		if open = a.bare; open {
			continue
		}
		out += draw("=", "=", "=", " =", "= ", "\n=\t")
		value := strings.ReplaceAll(a.value, "&", "&amp;")
		if a.fold {
			value = letters(value)
			if r.IntN(6) == 0 {
				value = "&#" + strconv.Itoa(int(value[0])) + ";" + value[1:]
			}
		}
		switch simple := !strings.ContainsAny(value, " \"'<>=`"); {
		case simple && r.IntN(3) == 0:
			out, open = out+value, true
		case r.IntN(3) == 0:
			out += "'" + strings.ReplaceAll(value, "'", "&#39;") + "'"
		default:
			out += `"` + strings.ReplaceAll(value, `"`, draw("&#34;", "&quot;")) + `"`
		}
	}
	slash := "/>"
	if open {
		// A "/" right after it is part of the value.
		slash = " />"
	}
	switch p.kind {
	case slashPiece:
		return out + slash
	case voidPiece:
		return out + draw(">", ">", slash, " >")
	}
	return out + draw(">", ">", ">", " >")
}
