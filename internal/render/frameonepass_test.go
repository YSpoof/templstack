package render

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"time"
)

// scanSpans is Spans as it was before the one pass: one scan of the
// document per mark (scanOccurrences) and, per span, a search of the rest
// of the document for the next open (scanSpan). The reference of
// TestSpansOnePassAgreesWithAScanPerMark.
func scanSpans(doc []byte, cuts []Cut, from, to int) (spans []Span) {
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
marks:
	for _, t := range marks {
		if t.ambiguous || alts[t.cut.mark] || byMark[t.cut.alt] != nil {
			continue
		}
		at := scanOccurrences(doc, t.cut.mark, from, to, t.notes)
		in := scanOccurrences(doc, t.cut.alt, from, to, t.notes-len(at))
		if len(at)+len(in) != t.notes {
			continue
		}
		found := make([]Span, 0, t.notes)
		for _, p := range at {
			span, ok := t.cut.scanSpan(doc, p)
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

func scanOccurrences(doc []byte, mark string, from, to, limit int) (at []int) {
	if mark == "" {
		return nil
	}
	for _, side := range [2][2]int{{0, from}, {to, len(doc)}} {
		for i := side[0]; len(at) <= limit; {
			j := bytes.Index(doc[i:side[1]], []byte(mark))
			if j < 0 {
				break
			}
			at = append(at, i+j)
			i += j + len(mark)
		}
	}
	return at
}

func (c Cut) scanSpan(doc []byte, at int) (Span, bool) {
	if c.close == "" {
		return Span{Start: at, End: at + c.part, With: c.with}, true
	}
	depth := 0
	for i := at + len(c.mark); i < len(doc); {
		o, cl := bytes.Index(doc[i:], []byte(c.open)), bytes.Index(doc[i:], []byte(c.close))
		switch {
		case cl < 0:
			return Span{}, false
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

// TestSpansOnePassAgreesWithAScanPerMark: Spans finds every mark in one
// pass over the document; it gives the spans a scan per mark gave, in
// their order, for any notes and any document: marks noted once, several
// times, not at all or with two cuts, written once, several times, not at
// all, unclosed, nested, in the region or across its ends, with an
// alternative, and marks that start one another or overlap.
func TestSpansOnePassAgreesWithAScanPerMark(t *testing.T) {
	rnd := rand.New(rand.NewPCG(7, 11))
	pick := func(n int) int { return rnd.IntN(n) }
	const textEnd, blockOpen, blockEnd = "<!--/ts$ T-->", "<!--ts% T ", "<!--/ts% T"
	var cuts []Cut
	var pieces []string
	for i := range 9 {
		text := fmt.Sprintf(`<!--ts$ T ab.1 ["row %d",[0]]-->`, i)
		block := fmt.Sprintf(`<!--ts%% T ab.2 [%d]-->`, i)
		value := fmt.Sprintf(` value="%d"`, i)
		model := fmt.Sprintf(` data-ts-model="T [%d]"`, i)
		cuts = append(cuts,
			MarkedSpan(text, text, text, textEnd),
			MarkedSpan(block, block, blockOpen, blockEnd),
			ExactSpan(value+model, value, ""),
			ExactSpan(" checked"+model, " checked", "").Or(ExactSpan(" open"+model, " open", "")),
			// A mark that starts another one, and one inside another.
			ExactSpan(value+model+model, value, " kept"),
			ExactSpan(model+value, model, ""),
		)
		pieces = append(pieces, text, block, value+model, " checked"+model, " open"+model, value+model+model, model+value, value, model)
	}
	pieces = append(pieces, textEnd, blockEnd+"-->", blockEnd+" [1,2]-->", blockEnd, blockOpen, "<p>x</p>", " ", "<", "<!--", "-->", "0")
	for round := range 4000 {
		// Few marks are searched one by one, more in one pass: both ways.
		var noted []Cut
		for range 1 + pick(3) + pick(2)*pick(30) {
			c := cuts[pick(len(cuts))]
			for range 1 + pick(2)*pick(3) {
				noted = append(noted, c)
			}
			if pick(12) == 0 {
				other := c
				other.with += "!"
				noted = append(noted, other)
			}
		}
		var b strings.Builder
		for range pick(40) {
			if pick(3) == 0 {
				b.WriteString(noted[pick(len(noted))].mark)
			} else {
				b.WriteString(pieces[pick(len(pieces))])
			}
		}
		doc := []byte(b.String())
		from, to := len(doc), len(doc)
		if pick(2) == 0 {
			from = pick(len(doc) + 1)
			to = from + pick(len(doc)-from+1)
		}
		got, want := Spans(doc, noted, from, to), scanSpans(doc, noted, from, to)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round %d: doc %q, region %d:%d, %d notes:\n got %+v\nwant %+v", round, doc, from, to, len(noted), got, want)
		}
	}
}

// TestSpansCostFollowsTheDocument: a layout that lists rows, each with a
// reactive text over live state and a capture of its own, notes one mark
// per row. A scan of the document per mark made 20000 rows cost minutes
// (a page of 3 MB, 20000 times); one pass costs a fraction of a second.
// The limit is far from both.
func TestSpansCostFollowsTheDocument(t *testing.T) {
	const rows = 20000
	var doc strings.Builder
	cuts := make([]Cut, 0, rows)
	for i := range rows {
		start := fmt.Sprintf(`<!--ts$ TOKEN ab.1 ["row %d",[0]]-->`, i)
		doc.WriteString(`<li class="row"><a href="/items/x">` + start + `0<!--/ts$ TOKEN--></a><span>some more of the row, as rows have</span></li>`)
		cuts = append(cuts, MarkedSpan(start, start, start, "<!--/ts$ TOKEN-->"))
	}
	page := []byte(doc.String())
	begin := time.Now()
	spans := Spans(page, cuts, len(page), len(page))
	if len(spans) != rows {
		t.Fatalf("%d spans of %d", len(spans), rows)
	}
	if took := time.Since(begin); took > 10*time.Second {
		t.Errorf("%d marks in a page of %d bytes took %v", rows, len(page), took)
	}
}
