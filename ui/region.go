package ui

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"io"
	"slices"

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
		// A csr=false page has no runtime to find its region: no comments.
		if !noRuntime(ctx) {
			hs.regionStart = render.CommentStart(ctx, regionMarker, "page")
			hs.regionEnd = render.CommentEnd(ctx, regionMarker)
			hs.regions++
		}
		if _, err := io.WriteString(w, hs.regionStart); err != nil {
			return err
		}
		if err := render.InRegion(ctx, func() error {
			// A view navigation's frame: the region stays empty, its
			// reads' results in the table (viewnav.go).
			if reads, ok := ctx.Value(viewSlotKey{}).([]render.ResourceRead); ok {
				keepReads(render.From(ctx), reads)
				return nil
			}
			return page.Render(inner, w)
		}); err != nil {
			return err
		}
		hs.afterRegion = len(hs.blocks)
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
// nothing. The span of each of cuts (render.Context.Cuts: a layout's live
// shard), where render.Spans finds it, counts as its stand-in; a span that
// crosses a part's bounds
// leaves the page without a digest. Every occurrence of each of removed
// (the render's token, its nonce) is left out: they differ per render.
// Each of the four parts is hashed after its length, so no content can
// stand for a boundary. The bytes are hashed where they are, without a copy
// of the page; 128 bits of SHA-256.
func frameDigest(doc []byte, hs *headState, table string, cuts []render.Cut, removed ...string) string {
	sections, ok := frameSections(doc, hs, cuts)
	if !ok {
		return ""
	}
	h := sha256.New()
	for _, pieces := range sections {
		writeSection(h, pieces, removed)
	}
	writeSection(h, [][]byte{[]byte(table)}, removed)
	return hex.EncodeToString(h.Sum(nil)[:16])
}

// frameSections returns the sections of doc's frame: before the head,
// between the head and the region, after the region, each in pieces with
// the spans of cuts as their stand-ins (cutSection). ok is false for a
// page without a frame digest: not one region, no head, or cuts that
// overlap or cross a section's bounds.
func frameSections(doc []byte, hs *headState, cuts []render.Cut) (sections [3][][]byte, ok bool) {
	if hs.regions != 1 {
		return sections, false
	}
	headStart, headEnd, ok := headBounds(doc)
	if !ok {
		return sections, false
	}
	start, end := []byte(hs.regionStart), []byte(hs.regionEnd)
	if bytes.Count(doc, start) != 1 || bytes.Count(doc, end) != 1 {
		return sections, false
	}
	open, close := bytes.Index(doc, start), bytes.Index(doc, end)
	if open < headEnd || close < open {
		return sections, false
	}
	spans, ok := cutSpans(render.Spans(doc, cuts, open, close+len(end)))
	if !ok {
		return sections, false
	}
	for i, bounds := range [3][2]int{{0, headStart}, {headEnd, open}, {close + len(end), len(doc)}} {
		if sections[i], ok = cutSection(doc, bounds[0], bounds[1], spans); !ok {
			return sections, false
		}
	}
	return sections, true
}

// cutSpans returns spans (render.Spans) in order, without a span inside
// another. ok is false when two spans overlap otherwise.
func cutSpans(spans []render.Span) (_ []render.Span, ok bool) {
	slices.SortFunc(spans, func(a, b render.Span) int { return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(b.End, a.End)) })
	kept := spans[:0]
	for _, span := range spans {
		switch {
		case len(kept) == 0 || span.Start >= kept[len(kept)-1].End:
			kept = append(kept, span)
		case span.End > kept[len(kept)-1].End:
			return nil, false
		}
	}
	return kept, true
}

// cutSection returns the section doc[from:to] in pieces, each span of
// spans (cutSpans) inside it as its stand-in; ok is false when a span
// crosses its bounds.
func cutSection(doc []byte, from, to int, spans []render.Span) (pieces [][]byte, ok bool) {
	at := from
	for _, span := range spans {
		if span.End <= from || span.Start >= to {
			continue
		}
		if span.Start < from || span.End > to {
			return nil, false
		}
		pieces = append(pieces, doc[at:span.Start], []byte(span.With))
		at = span.End
	}
	return append(pieces, doc[at:to]), true
}

// writeSection writes the pieces of a section to h, each as writeWithout
// does, after the section's length once removed is taken out, so no
// content can stand for the boundary between two sections.
func writeSection(h hash.Hash, pieces [][]byte, removed []string) {
	var n counter
	for _, piece := range pieces {
		writeWithout(&n, piece, removed)
	}
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(n)))
	for _, piece := range pieces {
		writeWithout(h, piece, removed)
	}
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
