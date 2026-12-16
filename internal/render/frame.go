package render

import (
	"bytes"
	"strings"
)

// The frame of a page render (ui.PageRegion) is what a navigation that
// replaces the page region alone keeps: everything outside the region. Its
// digest covers what the server rendered, except the spans the browser
// keeps current by itself, which a render notes as cuts: the digest takes
// a cut's stand-in in place of its span. A layout's live shard is one: its
// start comment counts without its generation, its content and what the
// content captures not at all (opaque).

// A Span is the part doc[Start:End] of a page render that the frame digest
// takes With in place of.
type Span struct {
	Start, End int
	With       string
}

// A Cut finds its span in doc, the whole page render; ok is false when it
// does not find it exactly, and the digest then covers the bytes as they
// are.
type Cut func(doc []byte) (span Span, ok bool)

// MarkedSpan returns the cut of the span that starts with mark, which the
// render wrote once (it carries the render's token), and ends after the
// close that matches it, each open between counting as one more level to
// close; the digest takes keep and close in place of it. A shard is
// MarkedSpan(start, start without its live word, "<!--ts# TOKEN ",
// "<!--/ts# TOKEN-->"); a text marker is MarkedSpan(start, start, start,
// "<!--/ts$ TOKEN-->"). A close that does not end the comment (-->) ends
// at the comment's end, whose rest the digest leaves out: a block's end
// comment, "<!--/ts% TOKEN", is followed by the identities of its state.
func MarkedSpan(mark, keep, open, close string) Cut {
	return func(doc []byte) (Span, bool) {
		at := bytes.Index(doc, []byte(mark))
		if at < 0 || bytes.Count(doc, []byte(mark)) != 1 {
			return Span{}, false
		}
		depth := 0
		for i := at + len(mark); i < len(doc); {
			o, c := bytes.Index(doc[i:], []byte(open)), bytes.Index(doc[i:], []byte(close))
			switch {
			case c < 0:
				return Span{}, false
			case o >= 0 && o < c:
				depth++
				i += o + len(open)
			case depth == 0:
				end := i + c + len(close)
				if !strings.HasSuffix(close, "-->") {
					rest := bytes.Index(doc[end:], []byte("-->"))
					if rest < 0 {
						return Span{}, false
					}
					end += rest + len("-->")
				}
				return Span{Start: at, End: end, With: keep + close}, true
			default:
				depth--
				i += c + len(close)
			}
		}
		return Span{}, false
	}
}

// InFrame reports whether what rc writes and captures now is part of the
// frame: outside the page region (InRegion) and every opaque span (Opaque);
// false without a render context.
func (rc *Context) InFrame() bool {
	return rc != nil && rc.regionDepth == 0 && rc.opaque == 0
}

// Cutting reports whether the frame digest may leave out what rc writes
// now: it is part of the frame (InFrame), and the render names its
// visitor (NamedVisitor). A page of no named visitor counts every byte of
// its frame, as two such pages count as one visitor's. The callers of
// Opaque, NoteCut and MarkLive's effects ask it.
func (rc *Context) Cutting() bool {
	return rc.InFrame() && rc.NamedVisitor
}

// Opaque runs render with what it writes and captures left out of the
// frame: the caller, which asked Cutting, notes the cut of its span
// (NoteCut), and FrameTable holds no entry that only its markers
// captured. Without a render context it runs render as it is.
func (rc *Context) Opaque(render func() error) error {
	if rc == nil {
		return render()
	}
	rc.opaque++
	defer func() { rc.opaque-- }()
	return render()
}

// NoteCut records c for the frame digest; the caller asked Cutting: a
// span inside the region or inside an opaque one is left out already.
func (rc *Context) NoteCut(c Cut) {
	rc.cuts = append(rc.cuts, c)
}

// Cuts returns the cuts NoteCut recorded, in order of writing.
func (rc *Context) Cuts() []Cut {
	if rc == nil {
		return nil
	}
	return rc.cuts
}
