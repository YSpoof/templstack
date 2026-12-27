package differ

import (
	"encoding/json/v2"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/coherence/payload"
)

// tokenSlots are the places a render's token is written (render.Token: 26
// characters of A-Z and 2-7), each followed by a space, a quote or "-->":
// each run's region has its render's, an island's content the browser
// loaded its shard answer's, an element kept across a navigation the
// render's it came with (keep.js). Only these are replaced by "T": a word
// of that form in a text node or another attribute stays as it is.
var tokenSlots = []*regexp.Regexp{
	// A marker comment and its end (render.CommentStart, CommentEnd): ts$
	// a reactive text (rx/ref/forms.go), ts! an effect (rx/ref/effect.go),
	// ts# a shard (render.ShardComments, ui/shard.go), ts% and ts%r a block
	// and its list (rx/ref/block.go, rx/ref/live.go), ts& the page region
	// (ui/region.go), ts= the signal table (internal/render/table.go).
	regexp.MustCompile(`(<!--/?ts(?:[$!#=&]|%r?) )[A-Z2-7]{26}\b`),
	// An attribute whose value starts with the token (render.Marker):
	// data-ts-REF handlers and toggles (rx/ref/toggle.go, rx/ref/leave.go),
	// data-ts-model (rx/ref/bind.go), data-ts-form and data-ts-field
	// (rx/ref/form.go), data-ts-ref (rx/elementref.go), data-ts-debug
	// (rx/debug); data-templstack-keep (rx/ref/keep.go); and outside the
	// region, data-templstack-token (render.TokenAttribute).
	regexp.MustCompile(`(\s(?:data-ts-[a-z0-9.\-]+|data-templstack-keep|data-templstack-token)=")[A-Z2-7]{26}\b`),
	// The mark of the code modules' preload links, outside the region
	// (ui/code.go).
	regexp.MustCompile(`(<link rel="modulepreload" href=")[A-Z2-7]{26}( code">)`),
}

// tokens returns markup with every token where tokens sit replaced by "T".
func tokens(markup string) string {
	for _, re := range tokenSlots {
		markup = re.ReplaceAllString(markup, "${1}T${2}")
	}
	return markup
}

// structure returns raw, a region's markup with its tokens replaced, without
// what differs by design between the server's markup and the view's, as
// internal/coherence/pages sets it aside, and a shard comment's payload,
// and with each element's attributes in name order (sortedAttributes).
// What stays is the structure: every framework comment with its kind and
// reference (block ids), every marker attribute with its reference, kind
// and target.
func structure(raw string) string {
	return sortedAttributes(payload.Strip(tokens(raw), payload.Markers, payload.Blocks, payload.Shards, payload.Fields))
}

var endIDs = regexp.MustCompile(`<!--/ts% T (\[[^\]]*\])-->`)

// stateIDs returns the state identities the region's blocks list in their
// end comments, each once, in order.
func stateIDs(raw string) []string {
	var ids []string
	for _, m := range endIDs.FindAllStringSubmatch(tokens(raw), -1) {
		var list []string
		if json.Unmarshal([]byte(m[1]), &list) != nil {
			ids = append(ids, "malformed "+m[1])
			continue
		}
		for _, id := range list {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// firstDifference returns where a and b first differ, with up to 120 bytes
// of each from a little before that place, or "" when they are equal.
func firstDifference(a, b string) string {
	if a == b {
		return ""
	}
	at := 0
	for at < len(a) && at < len(b) && a[at] == b[at] {
		at++
	}
	from := max(at-30, 0)
	cut := func(s string) string {
		end := min(from+120, len(s))
		if from > len(s) {
			return `""`
		}
		return fmt.Sprintf("%q", s[from:end])
	}
	return fmt.Sprintf("at byte %d:\n      server %s\n      browser %s", at, cut(a), cut(b))
}

// comparison is what differs between the server's run (A) and the
// browser's (B) of a page: each field "" when equal.
type comparison struct {
	render, markup, ids, title, after string
}

// defects lists the comparison's differences, one line each.
func (c comparison) defects() []string {
	var out []string
	for _, d := range []struct{ name, text string }{
		{"render", c.render}, {"markup", c.markup}, {"ids", c.ids}, {"title", c.title}, {"after interaction", c.after},
	} {
		if d.text != "" {
			out = append(out, d.name+": "+d.text)
		}
	}
	return out
}

// compareSnaps compares the region of the two runs at one moment: the
// development check's markup, then the structure (block references, marker
// references, kinds and targets), each with attributes in name order
// (sortedAttributes), then the state identities and the elements kept as
// the same nodes, and the title with the address shown, then the elements of
// the head region, attributes in name order. Each result is "" when equal,
// else the first difference.
func compareSnaps(a, b *snap) (markup, ids, title string) {
	switch {
	case a == nil && b == nil:
		return "", "", ""
	case a == nil || b == nil:
		return fmt.Sprintf("a region on one side only (server %v, browser %v)", a != nil, b != nil), "", ""
	}
	if a.Markup == nil || b.Markup == nil {
		markup = "block.js markup unavailable"
	} else {
		markup = firstDifference(sortedAttributes(tokens(*a.Markup)), sortedAttributes(tokens(*b.Markup)))
	}
	if markup == "" {
		if d := firstDifference(structure(a.Raw), structure(b.Raw)); d != "" {
			ids = "structure " + d
		}
	}
	if ids == "" {
		if sa, sb := stateIDs(a.Raw), stateIDs(b.Raw); !slices.Equal(sa, sb) {
			ids = fmt.Sprintf("state identities: server %v, browser %v", sa, sb)
		}
	}
	if ids == "" && !slices.Equal(a.Kept, b.Kept) {
		ids = fmt.Sprintf("kept nodes: server %v, browser %v", a.Kept, b.Kept)
	}
	if a.Title != b.Title || a.Path != b.Path {
		title = fmt.Sprintf("server %q at %s, browser %q at %s", a.Title, a.Path, b.Title, b.Path)
	}
	if title == "" {
		if d := firstDifference(sortedAttributes(a.Head), sortedAttributes(b.Head)); d != "" {
			title = "head region " + d
		}
	}
	return markup, ids, title
}

// compare compares run a (server navigations) with run b (browser). A
// navigation in place to an ssr=false page (csr) renders its view in both
// runs.
func compare(a, b outcome, csr bool) comparison {
	var c comparison
	var why []string
	want := "server"
	if csr {
		want = "browser"
	}
	if a.render() != want || a.nav.Swap != b.nav.Swap {
		why = append(why, fmt.Sprintf("server run %s/%s, browser run %s/%s", a.render(), a.nav.Swap, b.render(), b.nav.Swap))
	}
	if b.render() != "browser" {
		why = append(why, "the browser run was rendered by "+b.render()+reason(b.errors))
	}
	// The development check after the first view navigation to a route
	// (navigateCheck.js) compares the view's render with the server's.
	for _, e := range b.errors {
		if strings.Contains(e, "renders it differently from the server") {
			why = append(why, "development check: "+shortErrors([]string{e}))
		}
	}
	c.render = strings.Join(why, "; ")
	c.markup, c.ids, c.title = compareSnaps(a.before, b.before)
	if a.before == nil && b.before == nil {
		// After an interaction two runs may both have left the region; the
		// navigation that is measured shows one.
		c.markup = "no page region in either run: nothing was compared"
	}
	switch {
	case a.acted != b.acted:
		c.after = fmt.Sprintf("the interaction differs: server %q, browser %q", a.acted, b.acted)
	case a.acted != "":
		markup, ids, title := compareSnaps(a.after, b.after)
		var parts []string
		for _, p := range []string{markup, ids, title} {
			if p != "" {
				parts = append(parts, p)
			}
		}
		c.after = strings.Join(parts, "; ")
	}
	return c
}

// reason returns the runtime's report of why a view navigation went to the
// server, from errors, as ": REPORT", or "".
func reason(errors []string) string {
	for _, e := range errors {
		if strings.Contains(e, "the server renders it") || strings.Contains(e, "templstack:") {
			return ": " + shortErrors([]string{e})
		}
	}
	return ""
}
