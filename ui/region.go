package ui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// regionMarker is the kind of the comments around the page region,
// <!--ts& TOKEN page--> and <!--/ts& TOKEN-->; the browser runtime has the
// same value (region.js), both checked against browser/testdata/protocol.json.
const regionMarker = "ts&"

// PageRegion returns a component that renders page as the page region: the
// output of the page component inside its layouts, between two comments the
// browser finds it by. The generated route handler places it around every
// page and error page that has at least one layout; a page without layouts
// (one that writes the whole document) has none, since a comment before
// <!DOCTYPE html> would switch the document to quirks mode.
//
// The region has its own scope of identities (render.RegionInstance): its
// signals are "0:N", its shards "0.1", ..., so the layouts' identities do
// not depend on the page. In a page render, the digest of the document's
// frame, everything the body holds outside the region, is announced on the
// framework's script element (see Scripts); a navigation in place to a page
// of the same frame digest replaces only the region, and the layouts stay
// on screen with their state. Outside a page render it renders page alone.
func PageRegion(page templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		hs, ok := ctx.Value(headKey{}).(*headState)
		if !ok || render.From(ctx) == nil {
			return page.Render(ctx, w)
		}
		inner, err := render.EnterRegion(ctx)
		if err != nil {
			return err
		}
		hs.regionStart = render.CommentStart(ctx, regionMarker, "page")
		hs.regionEnd = render.CommentEnd(ctx, regionMarker)
		hs.regions++
		if _, err := io.WriteString(w, hs.regionStart); err != nil {
			return err
		}
		if err := render.InRegion(ctx, func() error { return page.Render(inner, w) }); err != nil {
			return err
		}
		_, err = io.WriteString(w, hs.regionEnd)
		return err
	})
}

// frameDigest returns the digest of the frame of doc, a page render before
// its signal table is placed, whose page region hs knows, or "" when the
// page has none: no region, more than one (a layout that placed its
// children twice), a head that cannot be scanned, or a region before the
// head's end. The frame is everything outside the head and the region:
// the doctype and the html element's start tag, the body's markup with the
// layouts' texts, attributes and markers, then table (render.FrameTable),
// what the layouts' markers start from. The head has a digest of its own
// (headDigest); the region's content, size and identities count for
// nothing. Every occurrence of each of removed (the render's token, its
// nonce) is left out: they differ per render. Each of the four parts is
// hashed after its length, so no content can stand for a boundary. The
// bytes are hashed where they are, without a copy of the page; 128 bits of
// SHA-256.
func frameDigest(doc []byte, hs *headState, table string, removed ...string) string {
	if hs.regions != 1 {
		return ""
	}
	headStart, headEnd, ok := headBounds(doc)
	if !ok {
		return ""
	}
	start, end := []byte(hs.regionStart), []byte(hs.regionEnd)
	if bytes.Count(doc, start) != 1 || bytes.Count(doc, end) != 1 {
		return ""
	}
	open, close := bytes.Index(doc, start), bytes.Index(doc, end)
	if open < headEnd || close < open {
		return ""
	}
	h := sha256.New()
	for _, section := range [][]byte{doc[:headStart], doc[headEnd:open], doc[close+len(end):], []byte(table)} {
		writeSection(h, section, removed)
	}
	return hex.EncodeToString(h.Sum(nil)[:16])
}

// writeSection writes section to h as writeWithout does, after its length
// once removed is taken out, so no content can stand for the boundary
// between two sections.
func writeSection(h hash.Hash, section []byte, removed []string) {
	var n counter
	writeWithout(&n, section, removed)
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(n)))
	writeWithout(h, section, removed)
}

// counter is a writer that counts the bytes written to it.
type counter int

func (c *counter) Write(b []byte) (int, error) {
	*c += counter(len(b))
	return len(b), nil
}

// headBounds returns where the head of doc starts (its start tag) and ends
// (its end tag, the body's start tag or the end of the document), scanning
// prefixes of doc first as the head digest does (headWindow); ok is false
// for a document without a head that can be scanned.
func headBounds(doc []byte) (start, end int, ok bool) {
	for size := headWindow; ; size *= 8 {
		prefix := doc[:min(size, len(doc))]
		s := scanHeadIn(prefix)
		whole := len(prefix) == len(doc)
		if s.found && s.ok && (s.end < len(prefix) || whole) {
			return s.start, s.end, true
		}
		if whole {
			return 0, 0, false
		}
	}
}

// writeWithout writes b to w without the occurrences of each of removed,
// the empty ones skipped, in pieces of b itself. Where two overlap, the one
// that starts first is left out.
func writeWithout(w io.Writer, b []byte, removed []string) {
	index := func(r string, from int) int {
		if r == "" {
			return -1
		}
		if i := bytes.Index(b[from:], []byte(r)); i >= 0 {
			return from + i
		}
		return -1
	}
	next := make([]int, len(removed))
	for i, r := range removed {
		next[i] = index(r, 0)
	}
	at := 0
	for {
		k := -1
		for i, n := range next {
			if n >= 0 && (k < 0 || n < next[k]) {
				k = i
			}
		}
		if k < 0 {
			_, _ = w.Write(b[at:])
			return
		}
		_, _ = w.Write(b[at:next[k]])
		at = next[k] + len(removed[k])
		for i, n := range next {
			if n >= 0 && n < at {
				next[i] = index(removed[i], at)
			}
		}
	}
}
