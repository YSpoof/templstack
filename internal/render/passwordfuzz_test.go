package render

import (
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// The invariants of the render-time scan for password inputs
// (WithholdPasswords), on generated pages of a fixed seed: what a page holds
// is known from how it was built, never from a second parser.

const (
	scanSeed = 22
	// scanPages is how many pages TestScanExact reads, breakPages how many
	// each mutation of breaking changes, soupPages those of TestScanSoup.
	scanPages, breakPages, soupPages = 1000, 60, 1500
)

// prober asks what the scan of a page withholds from each of scanFormNames.
type prober struct {
	*testing.T
	token string
	rc    *Context
	of    []*http.Request // the failed submission of each
}

func newProber(t *testing.T) *prober {
	t.Helper()
	withOutcomeSpec[scanFields](t)
	withTokens(t, true)
	p := &prober{T: t, token: strings.Repeat("A", 26), rc: &Context{}}
	// The same pages each run.
	p.rc.tokenOnce.Do(func() { p.rc.token = p.token })
	for _, name := range scanFormNames {
		r := httptest.NewRequest("POST", "/p", nil)
		p.of = append(p.of, r.WithContext(WithFormOutcome(r.Context(), &FormOutcome{Name: name})))
	}
	return p
}

// withheld returns the fields the scan of page withholds from each form, by
// scanFormNames, sorted; all is true where it withholds the whole outcome.
func (p *prober) withheld(page string) (fields [][]string, all bool) {
	for _, submission := range p.of {
		p.rc.Request = submission
		o := p.rc.outcome()
		o.passwords, o.withheld = nil, false
		p.rc.WithholdPasswords([]byte(page))
		fields = append(fields, slices.Sorted(maps.Keys(o.passwords)))
		all = all || o.withheld
	}
	return fields, all
}

// fromEvery fails unless the scan of page withholds each of names from every
// form, or the whole outcome.
func (p *prober) fromEvery(what, page string, names ...string) {
	p.Helper()
	fields, all := p.withheld(page)
	if all {
		return
	}
	for i, got := range fields {
		for _, name := range names {
			if !slices.Contains(got, name) {
				p.Fatalf("%s: %s travels to form %s in\n%q", what, name, scanFormNames[i], page)
			}
		}
	}
}

// exact fails unless the scan of html places each password input of page in
// the form page has it in, with scripting and without, in no doubt, and
// withholds that from each form and nothing else.
func (p *prober) exact(what string, page []piece, html string) {
	p.Helper()
	for reading, raw := range map[string][]string{"with scripting": rawText, "without": withoutScripting} {
		var got, want []string
		for _, piece := range page {
			if piece.password != "" && !(piece.at.noscript && reading == "with scripting") {
				want = append(want, piece.password+" of "+piece.owner)
			}
		}
		s := formScan{token: p.token, raw: raw}
		s.read(html)
		for _, c := range s.controls {
			if c.password {
				got = append(got, c.name+" of "+c.form.name)
			}
		}
		if !slices.Equal(got, want) || s.doubt || s.unread || s.form.open {
			p.Fatalf("%s, %s: %q, want %q; doubt %v, unread %v, open %v in\n%s", what, reading, got, want, s.doubt, s.unread, s.form.open, html)
		}
	}
	fields, all := p.withheld(html)
	for i, name := range scanFormNames {
		want := map[string]bool{}
		for _, piece := range page {
			if piece.password != "" && (piece.owner == "" || piece.owner == name) {
				want[piece.password] = true
			}
		}
		if !slices.Equal(fields[i], slices.Sorted(maps.Keys(want))) || all {
			p.Fatalf("%s: withheld from %s %q (all: %v), want %q in\n%s", what, name, fields[i], all, slices.Sorted(maps.Keys(want)), html)
		}
	}
}

// benign fails unless page changed in what a browser reads alike, and spelled
// otherwise each time, is read as page is; it returns how many end tags the
// change left out.
func (p *prober) benign(r *rand.Rand, page []piece) int {
	p.Helper()
	short, omitted := omitsEnds(r, page)
	p.exact("end tags left out", short, write(r, short))
	noted := addsTexts(r, short)
	p.exact("comments and texts added", noted, write(r, noted))
	return omitted
}

// broken fails unless each password input of page changed by mutate is
// withheld from every form; false when page has no place for it.
func (p *prober) broken(what string, mutate mutation, r *rand.Rand, page []piece) bool {
	p.Helper()
	changed := mutate(r, page)
	if changed == nil {
		return false
	}
	var names []string
	for _, piece := range changed {
		if piece.password != "" {
			names = append(names, piece.password)
		}
	}
	p.fromEvery(what, write(r, changed), names...)
	return true
}

// A page closed in order withholds from each form the password inputs that
// stand in it, and those that stand in none, in a template, in a form without
// a marker or that name a form; no doubt about it. So does the page with the
// end tags left out that HTML allows, with other quotes, cases, orders and
// spaces, with comments and texts between its tags.
func TestScanExact(t *testing.T) {
	p := newProber(t)
	omitted, passwords := 0, 0
	for n := range uint64(scanPages) {
		r := rand.New(rand.NewPCG(scanSeed, n))
		page := generatePage(scanSeed, n, p.token)
		p.exact("as generated", page, write(r, page))
		omitted += p.benign(r, page)
		for _, piece := range page {
			if piece.password != "" && piece.owner != "" {
				passwords++
			}
		}
	}
	if omitted < scanPages || passwords < scanPages {
		t.Errorf("%d end tags left out, %d password inputs of a form: too few to tell", omitted, passwords)
	}
}

// Fails closed: after each mutation that may make a browser read the page's
// forms otherwise, every password input left counts for every form.
func TestScanBroken(t *testing.T) {
	for _, what := range slices.Sorted(maps.Keys(breaking)) {
		t.Run(what, func(t *testing.T) {
			p := newProber(t)
			changed := 0
			for n := uint64(0); changed < breakPages; n++ {
				if n == 40*breakPages {
					t.Fatalf("%d pages of %d have a place for it", changed, n)
				}
				r := rand.New(rand.NewPCG(scanSeed+1, n))
				if p.broken(what, breaking[what], r, generatePage(scanSeed+1, n, p.token)) {
					changed++
				}
			}
		})
	}
}

// soupParts is what the soup is made of; no plaintext, which nothing ends.
var soupParts = append(strings.Fields(`< > / = " ' & </ <! <? <!-- --> --!> !-- - ]]> <![CDATA[ x < > a=" a=' a=
	<form <input <title <style <script <textarea <noscript <svg <math <select <template <table <td <b <a <p <div <desc <object <iframe <xmp
	</form </title </style </script </textarea </noscript </svg </math </select </template </table </td </b </a </p </div </desc
	<form> </form> <title> </title> <script> </script> <noscript> </noscript> <svg> </svg> <select> </select> <template> </template> <style> <b> </b> <div> </div>
	form input type=password type=text name=N3 name="N4" form=x <input/type=password/name=N5> data-ts-form=`),
	" ", "\n", "\x00", "\x01", "\x0b", "\f", "é", "\u0130", "\xff", `<input type="password" name="N2">`, `<form data-ts-form="TOKEN [&#34;f&#34;]">`, `<form data-ts-form='TOKEN ["g"]'>`)

// soup returns random parts, of size bytes or a little more.
func soup(r *rand.Rand, size int, token string) string {
	var b strings.Builder
	for b.Len() < size {
		b.WriteString(soupParts[r.IntN(len(soupParts))])
	}
	return strings.ReplaceAll(b.String(), "TOKEN", token)
}

// anyText fails unless what holds of any text holds of text. Without a parser
// that is: the scan returns, the same each time, and it reads two password
// inputs that no text between takes from a browser's tokenizer.
//
// The first starts the page, in g: nothing before it changes how it is read.
// The second follows resync, which ends whatever tag, quoted value, comment,
// CDATA section or raw text the text leaves open (all but plaintext) and then
// the open form: a browser reads an input there that stands in no form, or
// one that the scan cannot place. Which form an input within the text belongs
// to only a parser tells: nothing is asserted of those.
func (p *prober) anyText(text string) {
	p.Helper()
	first := `<form data-ts-form='` + p.token + ` ["g"]'><input type="password" name="N0"></form>`
	resync := `x'">-->]]>` + strings.Join(ends(strings.Join(rawText, " ")), "")
	page := first + text + resync + `</form><input type="password" name="N1">`
	fields, all := p.withheld(page)
	again, allAgain := p.withheld(page)
	if all != allAgain || !slices.EqualFunc(fields, again, slices.Equal[[]string]) {
		p.Fatalf("read twice: %q %v, then %q %v of\n%q", fields, all, again, allAgain, page)
	}
	if !all && !slices.Contains(fields[slices.Index(scanFormNames, "g")], "N0") {
		p.Fatalf("N0 travels to form g in\n%q", page)
	}
	if indexASCIIFold(text, "plaintext") < 0 {
		p.fromEvery("after any text", page, "N1")
	}
}

// Any text is read, in a time linear in it, and hides no password input
// after it.
func TestScanSoup(t *testing.T) {
	p := newProber(t)
	for n := range uint64(soupPages) {
		r := rand.New(rand.NewPCG(scanSeed+2, n))
		p.anyText(soup(r, r.IntN(400), p.token))
	}
	for n := range uint64(3) {
		text := soup(rand.New(rand.NewPCG(scanSeed+3, n)), 200_000, p.token)
		start := time.Now()
		p.rc.WithholdPasswords([]byte(text))
		if took := time.Since(start); took > 2*time.Second {
			t.Errorf("soup %d: scanned in %v", n, took)
		}
	}
}

// FuzzPasswordScan: the invariants of TestScanExact and TestScanBroken on the
// page that seed makes, and those of TestScanSoup on text.
func FuzzPasswordScan(f *testing.F) {
	for seed, text := range []string{
		"", "<", "<!--", `<p a="`, "<title", "<script><!--<script>", "<svg><![CDATA[<title>", "<select><textarea>", "<noscript><!--",
		"<template><form><svg><style><p>", "</form\x00><title\x0b>", "\xff<t\u0130tle><input name=N1 type=password",
	} {
		f.Add(uint64(seed), text)
	}
	whats := slices.Sorted(maps.Keys(breaking))
	f.Fuzz(func(t *testing.T, seed uint64, text string) {
		p := newProber(t)
		r := rand.New(rand.NewPCG(scanSeed+4, seed))
		page := generatePage(scanSeed+4, seed, p.token)
		p.exact("as generated", page, write(r, page))
		p.benign(r, page)
		what := whats[seed%uint64(len(whats))]
		p.broken(what, breaking[what], r, page)
		p.anyText(text)
	})
}
