package render

import (
	"bytes"
	"slices"
	"strings"
)

// The frame of a page render (ui.PageRegion) is what a navigation that
// replaces the page region alone keeps: everything outside the region. Its
// digest covers what the server rendered, except the spans the browser
// keeps current by itself (live.go), which a render notes as cuts: the
// digest takes a cut's stand-in in place of its span. A layout's live shard
// is one: its start comment counts without its generation, its content and
// what the content captures not at all (opaque).

// A Span is the part doc[Start:End] of a page render that the frame digest
// takes With in place of.
type Span struct {
	Start, End int
	With       string
}

// A Cut is a span the render noted (NoteCut) by mark, the text it wrote
// where the span starts, which holds the render's token: the render cannot
// know where its bytes land, so Spans finds them. The zero Cut cuts
// nothing.
type Cut struct {
	mark string
	// part is the length of an ExactSpan, with its stand-in; alt and
	// altPart are the mark and length of the one the page may hold in its
	// place (Or). A MarkedSpan ends at the close that matches it, open and
	// close each a level.
	part, altPart          int
	with, open, close, alt string
}

// Or returns c, an ExactSpan, as the cut of either c or alt, another
// ExactSpan of the same stand-in, wherever the page holds one of them: a
// bool binding notes checked, which OpenRef renames open on a details
// element after the note.
func (c Cut) Or(alt Cut) Cut {
	c.alt, c.altPart = alt.mark, alt.part
	return c
}

// MarkedSpan returns the cut of the span that starts with mark and ends
// after the close that matches it, each open between counting as one more
// level to close; the digest takes keep and close in place of it. A shard
// is MarkedSpan(start, start without its live word, "<!--ts# TOKEN ",
// "<!--/ts# TOKEN-->"); a text marker is MarkedSpan(start, start, start,
// "<!--/ts$ TOKEN-->"). A close that does not end the comment (-->) ends
// at the comment's end, whose rest the digest leaves out: a block's end
// comment, "<!--/ts% TOKEN", is followed by the identities of its state.
func MarkedSpan(mark, keep, open, close string) Cut {
	if close == "" {
		return Cut{}
	}
	return Cut{mark: mark, with: keep, open: open, close: close}
}

// span returns the span of c whose mark is at at in doc; ok is false for
// a MarkedSpan that is never closed.
func (c Cut) span(doc []byte, at int) (Span, bool) {
	if c.close == "" {
		return Span{Start: at, End: at + c.part, With: c.with}, true
	}
	depth := 0
	for i := at + len(c.mark); i < len(doc); {
		cl := bytes.Index(doc[i:], []byte(c.close))
		if cl < 0 {
			return Span{}, false
		}
		// An open counts only before the close: it is searched no further,
		// or a span would cost the rest of the document.
		o := bytes.Index(doc[i:min(len(doc), i+cl+len(c.open))], []byte(c.open))
		switch {
		case o >= 0 && o < cl:
			depth++
			i += o + len(c.open)
		case depth == 0:
			end := i + cl + len(c.close)
			if !strings.HasSuffix(c.close, "-->") {
				rest := bytes.Index(doc[end:], []byte("-->"))
				if rest < 0 {
					return Span{}, false
				}
				end += rest + len("-->")
			}
			return Span{Start: at, End: end, With: c.with + c.close}, true
		default:
			depth--
			i += cl + len(c.close)
		}
	}
	return Span{}, false
}

// Spans returns the spans of cuts in doc, a page render whose region is
// doc[from:to], which counts for nothing: the render cannot tell which
// occurrence of a mark it wrote, so it counts them. A mark noted n times,
// each by the same cut, that doc holds exactly n times outside the region
// (one component placed twice over one live state) gives the span at each;
// any other count, two cuts of one mark that differ in what they keep, or
// a mark that is another cut's alternative (Or), gives none, and those
// bytes count as they are: a copy that no note stands for is never cut,
// and a copy that cannot be cut (a span never closed) keeps every copy.
// The occurrences of a mark and its alternative count together. All the
// marks together cost one pass over doc (starts), and each span its own
// length.
func Spans(doc []byte, cuts []Cut, from, to int) (spans []Span) {
	type tally struct {
		cut       Cut
		notes     int
		ambiguous bool
	}
	var marks []*tally
	byMark, alts := map[string]*tally{}, map[string]bool{}
	for _, c := range cuts {
		t := byMark[c.mark]
		switch {
		case c.mark == "":
		case t == nil:
			byMark[c.mark] = &tally{cut: c, notes: 1}
			marks = append(marks, byMark[c.mark])
		case t.cut != c:
			t.ambiguous = true
		default:
			t.notes++
		}
		if c.alt != "" {
			alts[c.alt] = true
		}
	}
	counted := func(t *tally) bool { return !t.ambiguous && !alts[t.cut.mark] && byMark[t.cut.alt] == nil }
	var wanted []string
	for _, t := range marks {
		if counted(t) {
			wanted = append(wanted, t.cut.mark, t.cut.alt)
		}
	}
	found := starts(doc, wanted)
marks:
	for _, t := range marks {
		if !counted(t) {
			continue
		}
		at := outside(found[t.cut.mark], len(t.cut.mark), from, to, t.notes)
		in := outside(found[t.cut.alt], len(t.cut.alt), from, to, t.notes-len(at))
		if len(at)+len(in) != t.notes {
			continue
		}
		// All of a mark's copies or none: one never closed keeps them all.
		found := make([]Span, 0, t.notes)
		for _, p := range at {
			span, ok := t.cut.span(doc, p)
			if !ok {
				continue marks
			}
			found = append(found, span)
		}
		for _, p := range in {
			found = append(found, Span{Start: p, End: p + t.cut.altPart, With: t.cut.with})
		}
		spans = append(spans, found...)
	}
	return spans
}

// scanEach is how many marks are still searched one by one: a search for
// one text is faster than the pass for many.
const scanEach = 4

// starts returns where each of marks starts in doc, in order, overlapping
// starts included; an empty mark starts nowhere. A few marks are searched
// one by one. More cost one pass over doc: at each byte that a mark starts
// with, the marks, sorted, are searched for the one that stands there. It
// is one at most while no mark starts another; marks that do are searched
// one by one, too.
func starts(doc []byte, marks []string) map[string][]int {
	sorted := slices.Compact(slices.Sorted(slices.Values(marks)))
	if len(sorted) > 0 && sorted[0] == "" {
		sorted = sorted[1:]
	}
	found := make(map[string][]int, len(sorted))
	apart := len(sorted) <= scanEach
	texts := make([][]byte, len(sorted))
	var first [256]bool
	for i, m := range sorted {
		texts[i], first[m[0]] = []byte(m), true
		apart = apart || i > 0 && strings.HasPrefix(m, sorted[i-1])
	}
	if apart {
		for i, m := range sorted {
			for p := 0; ; p++ {
				next := bytes.Index(doc[p:], texts[i])
				if next < 0 {
					break
				}
				p += next
				found[m] = append(found[m], p)
			}
		}
		return found
	}
	for p, c := range doc {
		if !first[c] {
			continue
		}
		// Sorted, the marks that sort before what stands here, the one that
		// stands here and those that sort after follow one another.
		i, ok := slices.BinarySearchFunc(texts, doc[p:], func(mark, here []byte) int {
			return bytes.Compare(mark, here[:min(len(mark), len(here))])
		})
		if ok {
			found[sorted[i]] = append(found[sorted[i]], p)
		}
	}
	return found
}

// outside returns those of at, where a mark of n bytes starts in doc
// (starts), that lie outside doc[from:to], none overlapping another; it
// stops once it holds more than limit.
func outside(at []int, n, from, to, limit int) (kept []int) {
	free := 0 // where the next one may start
	for _, p := range at {
		if len(kept) > limit {
			break
		}
		if p < free || p < to && p+n > from {
			continue
		}
		kept = append(kept, p)
		free = p + n
	}
	return kept
}

// InFrame reports whether what rc writes and captures now is part of the
// frame: outside the page region (InRegion) and every opaque span (Opaque);
// false without a render context.
func (rc *Context) InFrame() bool {
	return rc != nil && rc.regionDepth == 0 && rc.opaque == 0
}

// Cutting reports whether the frame digest may leave out live content rc
// writes now, which may be one visitor's: it is part of the frame
// (InFrame), and the render names its visitor (NamedVisitor). A page of no
// named visitor counts it, as two such pages count as one visitor's. The
// caller of Opaque asks it; a marker's span asks Followed, which leaves URL
// state out for any page, and a block's body FollowedLive.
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

// NoteCut records c for the frame digest; the caller asked Cutting or
// Followed: a span inside the region or inside an opaque one is left out already.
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
