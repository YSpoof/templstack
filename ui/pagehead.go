package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// headMarker is the kind of the comments around the head region,
// <!--ts^ TOKEN--> and <!--/ts^ TOKEN-->; the browser runtime has the same
// value (navigateSwap.js), both checked against browser/testdata/protocol.json.
const headMarker = "ts^"

// Head returns a component whose children set the document's title and
// descriptive metadata: title elements, meta elements that only describe
// the page (description, Open Graph and the like) and link elements that
// load no stylesheet (canonical, alternate). A page, a layout or an error
// page places it anywhere:
//
//	@ui.Head() {
//		<title>{ post.Title }</title>
//		<meta name="description" content={ post.Summary }/>
//	}
//
// In a page render it writes nothing where it stands: its children render
// with the render's context, and once the whole page has rendered they are
// written in the head region at the end of the document's head, merged with
// the head's own title and descriptive meta elements. Each call is one
// block, in render order; a block replaces every earlier element with a key
// it holds (title; a meta's name, else property, else itemprop; a link's
// rel) and keeps its own repeats, and the document keeps one title, the
// last. So a layout's defaults go before { children... } and the page's own
// win. Any other content (a stylesheet, a script, another element, text, a
// reactive value) fails the render, as does Head inside a shard, inside
// another Head, or in a document without a readable head. Outside a page
// render it writes nothing. A Go page function writes ui.Wrap(ui.Head(), c).
func Head() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if render.InShard(ctx) {
			return errors.New("ui.Head: a shard cannot change the head, which belongs to the page; set it in the page or a layout")
		}
		hs, ok := ctx.Value(headKey{}).(*headState)
		if !ok {
			return nil
		}
		if ctx.Value(blockKey{}) != nil {
			return errors.New("ui.Head inside ui.Head")
		}
		var buf bytes.Buffer
		children := templ.GetChildren(ctx)
		if err := children.Render(context.WithValue(templ.ClearChildren(ctx), blockKey{}, true), &buf); err != nil {
			return err
		}
		block, err := readBlock(buf.Bytes(), render.Must(ctx, "ui.Head").Token())
		if err != nil {
			return err
		}
		hs.used = true
		hs.blocks = append(hs.blocks, block)
		return nil
	})
}

// blockKey marks the context of the children of a Head.
type blockKey struct{}

// headElement is one element of the head region: its key (tag.key) and
// its markup as rendered.
type headElement struct {
	key  string
	html []byte
}

// allowedHead says what Head may hold.
const allowedHead = "it may hold only title, descriptive meta and link elements that load no stylesheet"

// headOnly are the elements of a head besides title: one of them that Head
// may not hold counts toward the head digest.
var headOnly = map[string]bool{"base": true, "link": true, "meta": true, "noscript": true, "script": true, "style": true, "template": true}

// readBlock reads what one Head rendered: title elements and meta and link
// elements that do not count toward the head digest (tag.counts), with
// white space and comments between them, which are dropped. Anything else
// is an error naming it, and so is the render's token anywhere: a marker of
// a reactive value, which the head does not update.
func readBlock(b []byte, token string) ([]headElement, error) {
	lower := asciiLower(b)
	var out []headElement
	for i := 0; i < len(b); {
		if b[i] != '<' {
			j := bytes.IndexByte(b[i:], '<')
			if j < 0 {
				j = len(b) - i
			}
			if text := bytes.Trim(b[i:i+j], " \t\n\r\f"); len(text) != 0 {
				return nil, fmt.Errorf("ui.Head holds the text %q; %s", clip(string(text)), allowedHead)
			}
			i += j
			continue
		}
		if bytes.HasPrefix(lower[i:], []byte("<!--")) {
			end := bytes.Index(b[i+4:], []byte("-->"))
			if end < 0 {
				return nil, fmt.Errorf("ui.Head holds an unclosed comment; %s", allowedHead)
			}
			if bytes.Contains(b[i:i+4+end+3], []byte(token)) {
				return nil, errors.New("ui.Head holds a reactive value, which the head does not update; pass a plain value")
			}
			i += 4 + end + 3
			continue
		}
		t, ok := scanTag(b, lower, i)
		if !ok {
			return nil, fmt.Errorf("ui.Head holds an unclosed tag; %s", allowedHead)
		}
		next := t.end
		if !t.closing && t.name == "title" {
			if _, next, ok = contentEnd(b, lower, t); !ok {
				return nil, fmt.Errorf("ui.Head holds an unclosed <title>; %s", allowedHead)
			}
		}
		switch {
		case t.closing:
			return nil, fmt.Errorf("ui.Head holds %s without its start tag; %s", t.describe(), allowedHead)
		case t.name == "title", (t.name == "meta" || t.name == "link") && !t.counts():
		case t.dataBlock() != "":
			return nil, fmt.Errorf("ui.Head holds <script type=%q>, a data block; put it in the page's body: a head that differs from page to page makes every navigation a document load", t.dataBlock())
		case headOnly[t.name]:
			return nil, fmt.Errorf("ui.Head holds %s, which counts toward the head digest, so pages would load as documents; put it in the layout's head", t.describe())
		default:
			return nil, fmt.Errorf("ui.Head holds %s; %s", t.describe(), allowedHead)
		}
		if bytes.Contains(b[i:next], []byte(token)) {
			return nil, fmt.Errorf("ui.Head holds a reactive value in <%s>, which the head does not update; pass a plain value", t.name)
		}
		out = append(out, headElement{key: t.key(), html: b[i:next]})
		i = next
	}
	return out, nil
}

// key returns the key of a head element: "title"; a meta's name, else its
// property, else its itemprop; a link's rel tokens. A later block replaces
// the earlier elements with a key it holds.
func (t tag) key() string {
	switch t.name {
	case "meta":
		for _, name := range []string{"name", "property", "itemprop"} {
			if v, ok := t.get(name); ok {
				return "meta " + strings.TrimSpace(v)
			}
		}
		return "meta"
	case "link":
		rel, _ := t.get("rel")
		return "link " + strings.Join(strings.Fields(rel), " ")
	}
	return t.name
}

// dataBlock returns the type of a script element that is a data block of
// the types the framework knows, application/ld+json or application/json,
// stripped of ASCII white space as the HTML standard compares it; else "".
func (t tag) dataBlock() string {
	typ, _ := t.get("type")
	typ = strings.Trim(typ, " \t\n\f\r")
	if t.name != "script" || t.closing || typ != "application/ld+json" && typ != "application/json" {
		return ""
	}
	return typ
}

// describe returns the tag for an error message: its name and, for meta
// and link, the attributes that decide whether it counts.
func (t tag) describe() string {
	shown := map[string][]string{"link": {"rel", "as"}, "meta": {"http-equiv", "name", "property", "itemprop"}}[t.name]
	var b strings.Builder
	b.WriteString("<")
	if t.closing {
		b.WriteString("/")
	}
	b.WriteString(clip(t.name))
	others := false
	for _, a := range t.attrs {
		if slices.Contains(shown, a.name) && a.valueStart >= 0 {
			fmt.Fprintf(&b, " %s=%q", a.name, clip(a.value))
		} else {
			others = true
		}
	}
	if others && shown != nil {
		b.WriteString(" ...")
	}
	b.WriteString(">")
	return b.String()
}

// clip shortens s for an error message.
func clip(s string) string {
	const most = 40
	if len(s) <= most {
		return s
	}
	return s[:most] + "..."
}

// mergeHead merges blocks in order: each replaces every element before it
// with a key it holds and keeps its own repeats. Of the titles left, all
// from one block, the last stays.
func mergeHead(blocks [][]headElement) []headElement {
	var out []headElement
	for _, block := range blocks {
		keys := map[string]bool{}
		for _, e := range block {
			keys[e.key] = true
		}
		out = slices.DeleteFunc(out, func(e headElement) bool { return keys[e.key] })
		out = append(out, block...)
	}
	lastTitle := -1
	for i, e := range out {
		if e.key == "title" {
			lastTitle = i
		}
	}
	merged := out[:0]
	for i, e := range out {
		if e.key != "title" || i == lastTitle {
			merged = append(merged, e)
		}
	}
	return merged
}

// placeHead writes the head region of a page render that placed Scripts or
// Head: the head's own title and descriptive meta elements, the earliest
// block, merged with the blocks of Head (mergeHead), at the end of the head
// between <!--ts^ TOKEN--> and <!--/ts^ TOKEN-->; the elements leave their
// former places. Every element of the region is one the head digest leaves
// out, and so are the comments, so the digest does not change. A head that
// cannot be scanned, or holds text, which would join text around a removed
// element, gets no region; with Head used that, and a document without a
// head element, is an error. A csr=false page (headState.plain) gets the
// merged elements at the end of its head without the comments, which only
// the runtime reads.
//
// In a view navigation's frame document (headState.view), whose page
// region the browser renders, the region is written in two parts: the
// head's elements merged with the blocks added before the page region
// closed, <!--ts^ TOKEN page-->, then the blocks added after it merged.
// The browser merges the first part, the page's blocks and the second part
// (browser/viewHead.js), which gives what one merge of every block in
// render order gives, and removes the separator.
func placeHead(doc []byte, hs *headState, rc *render.Context) ([]byte, error) {
	if hs.attr == "" && !hs.used {
		return doc, nil
	}
	s := scanHead(doc)
	switch {
	case !s.found && hs.used:
		return nil, errors.New("ui.Head: the document has no head element; render the page inside a layout that writes <head>")
	case (!s.ok || s.text) && hs.used:
		return nil, errors.New("ui.Head: the head cannot be read (an unclosed comment, tag or raw text, or text in the head)")
	case !s.found || !s.ok || s.text:
		return doc, nil
	}
	literal := make([]headElement, len(s.spans))
	for i, sp := range s.spans {
		literal[i] = headElement{key: sp.tag.key(), html: doc[sp.start:sp.end]}
	}
	token := rc.Token()
	var out bytes.Buffer
	last := 0
	for _, sp := range s.spans {
		out.Write(doc[last:sp.start])
		last = sp.end
	}
	out.Write(doc[last:s.end])
	blocks := append([][]headElement{literal}, hs.blocks...)
	if hs.plain {
		writeHead(&out, mergeHead(blocks))
		out.Write(doc[s.end:])
		return out.Bytes(), nil
	}
	out.WriteString("<!--" + headMarker + " " + token + "-->")
	if hs.view {
		writeHead(&out, mergeHead(blocks[:1+hs.afterRegion]))
		out.WriteString("<!--" + headMarker + " " + token + " page-->")
		blocks = blocks[1+hs.afterRegion:]
	}
	writeHead(&out, mergeHead(blocks))
	out.WriteString("<!--/" + headMarker + " " + token + "-->")
	out.Write(doc[s.end:])
	return out.Bytes(), nil
}

// writeHead writes the markup of each element of list to b.
func writeHead(b *bytes.Buffer, list []headElement) {
	for _, e := range list {
		b.Write(e.html)
	}
}
