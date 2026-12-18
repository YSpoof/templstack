// Package payload holds what differs by design between the markup the
// server writes and the markup the browser writes from a block or a view,
// for the suites that compare the two: internal/coherence/blocks,
// internal/coherence/pages and internal/differ. A suite names the sets it
// sets aside; what it leaves out it compares byte for byte.
package payload

import "regexp"

// Rule replaces what one kind of marker carries by a placeholder, keeping
// its structure: its kind, its references and its target.
type Rule struct {
	re   *regexp.Regexp
	with string
}

var (
	// Markers are the payloads of reactive texts, effects, data-ts-REF
	// markers and bindings: JSON on the server, @N in the browser.
	Markers = []Rule{
		{regexp.MustCompile(`<!--ts\$ ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts$ $1 $2 P-->"},
		{regexp.MustCompile(`<!--ts! ([^ ]+) ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts! $1 $2 $3 P-->"},
		{regexp.MustCompile(`(data-ts-[0-9a-f]+\.[0-9]+="[^ "]+ [^ "]+ [^ "]+) [^"]*"`), `$1 P"`},
		{regexp.MustCompile(`(data-ts-model="[^ "]+) [^"]*?((?: (?:lazy|debounce:[0-9]+))?)"`), `$1 P$2"`},
	}
	// Blocks are a block's start payload, its end comment's identities and
	// a list's start comment.
	Blocks = []Rule{
		{regexp.MustCompile(`<!--ts% ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts% $1 $2 P-->"},
		{regexp.MustCompile(`<!--/ts% ([^ ]+?)(?: [^>]*)?-->`), "<!--/ts% $1-->"},
		{regexp.MustCompile(`<!--ts%r ([^ ]+) [^>]*-->`), "<!--ts%r $1 -->"},
	}
	// Shards are the payloads of shard comments.
	Shards = []Rule{
		{regexp.MustCompile(`<!--ts# ([^ ]+) ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts# $1 $2 $3 P-->"},
	}
	// Fields are a field marker's capture: a reference to the table on the
	// server, inline in the browser (formRender.js formField). Its path and
	// its id stay, with the quotes as written: &#34; by the renderers,
	// &quot; by a serialized DOM.
	Fields = []Rule{
		{regexp.MustCompile(`(data-ts-field="[^ "]+ )\[[^"]*?(,(?:&quot;|&#34;)[^&"]*(?:&quot;|&#34;),(?:&quot;|&#34;)[^&"]*(?:&quot;|&#34;)\]")`), `$1[C$2`},
	}
)

// Strip returns html with what the rules of sets match replaced by their
// placeholders.
func Strip(html string, sets ...[]Rule) string {
	for _, set := range sets {
		for _, r := range set {
			html = r.re.ReplaceAllString(html, r.with)
		}
	}
	return html
}
