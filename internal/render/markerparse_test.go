package render

import (
	"context"
	"encoding/json/v2"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// runtimeScriptStart is the start of a runtime script element as
// ui.Scripts writes it, with a runtime directory of zeros.
const runtimeScriptStart = RuntimeScriptPrefix + `000000000000000000000000/runtime.js"`

func TestRuntimeScriptPattern(t *testing.T) {
	if !regexp.MustCompile(`^` + RuntimeScriptPattern + `$`).MatchString(runtimeScriptStart) {
		t.Errorf("%s does not match %s", RuntimeScriptPattern, runtimeScriptStart)
	}
}

// tokenContext returns a context with a render context and its token.
func tokenContext() (context.Context, string) {
	rc := &Context{}
	return With(context.Background(), rc), rc.Token()
}

// TestPageTokenRoundTrip: the token TokenAttribute announces on the
// runtime's script element is the one PageToken reads; a forged
// announcement elsewhere is not read.
func TestPageTokenRoundTrip(t *testing.T) {
	ctx, token := tokenContext()
	page := `<html><head><meta data-templstack-token="FORGED">` + runtimeScriptStart + TokenAttribute(ctx) + `></script></head></html>`
	if got := PageToken(page); got != token {
		t.Errorf("PageToken = %q, want %q", got, token)
	}
	if got := PageToken(`<p data-templstack-token="X">no runtime</p>`); got != "" {
		t.Errorf("without the runtime's script: %q", got)
	}
}

// TestShardStartsSharedTable: every start form of shards.json written by
// ShardComments reads back, nested and in document order; the malformed
// forms and starts of another token are skipped.
func TestShardStartsSharedTable(t *testing.T) {
	var table shardTable
	readShared(t, "shards.json", &table)
	ctx, token := tokenContext()
	var page strings.Builder
	var want []ShardStart
	for _, row := range table.Starts {
		start, _ := ShardComments(ctx, row.Name, row.Instance, row.Words, row.Payload)
		page.WriteString("<div>" + start + "<p>content</p>")
		live := ""
		for _, w := range row.Words {
			if gen, ok := strings.CutPrefix(w, "live="); ok {
				live = gen
			}
		}
		want = append(want, ShardStart{Name: row.Name, Instance: row.Instance, Payload: CommentEscaper.Replace(row.Payload), Live: live})
	}
	for range table.Starts {
		page.WriteString(CommentEnd(ctx, "ts#") + "</div>")
	}
	for _, bad := range table.Malformed {
		page.WriteString("<!--" + strings.ReplaceAll(bad, "TOKEN", token) + "-->")
	}
	page.WriteString(`<!--ts# OTHERTOKEN hello.results 1 []-->`)
	got := ShardStarts(page.String(), token)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ShardStarts:\n got %+v\nwant %+v", got, want)
	}
}

// TestShardStartsPayload: a payload with spaces and escaped characters is
// returned as written, valid JSON.
func TestShardStartsPayload(t *testing.T) {
	ctx, token := tokenContext()
	payload := `[[0,"t","a <b> - c"],"10"]`
	start, end := ShardComments(ctx, "x.results", "2.1", []string{"debounce=300"}, payload)
	got := ShardStarts("<ul>"+start+"<li>a</li>"+end+"</ul>", token)
	if len(got) != 1 || got[0].Payload != CommentEscaper.Replace(payload) {
		t.Fatalf("ShardStarts = %+v", got)
	}
	var entries []any
	if err := json.Unmarshal([]byte(got[0].Payload), &entries); err != nil || entries[0].([]any)[2] != "a <b> - c" {
		t.Errorf("payload %s: %v %v", got[0].Payload, entries, err)
	}
}

// protocolAttributes reads the attribute names and the head marker of
// browser/testdata/protocol.json.
func protocolAttributes(t *testing.T) (attributes []string, headMarker string) {
	t.Helper()
	data, err := os.ReadFile("../../browser/testdata/protocol.json")
	if err != nil {
		t.Fatal(err)
	}
	var protocol struct {
		Attributes []string `json:"attributes"`
		HeadMarker string   `json:"headMarker"`
	}
	if err := json.Unmarshal(data, &protocol); err != nil {
		t.Fatal(err)
	}
	return protocol.Attributes, protocol.HeadMarker
}

// TestFrameworkAttributesCovered: StripFramework removes every attribute
// of protocol.json, and one the framework may add later, by its prefix;
// the head marker is among the kinds it removes.
func TestFrameworkAttributesCovered(t *testing.T) {
	attributes, headMarker := protocolAttributes(t)
	for _, name := range append(attributes, "data-templstack-later", "DATA-TEMPLSTACK-UPPER") {
		for _, tag := range []string{`<p ` + name + `="v">`, `<p ` + name + `>`, `<p a ` + name + `=v b>`} {
			if got := StripFramework(tag, "T"); got != "<p>" && got != "<p a b>" {
				t.Errorf("%s: %s", tag, got)
			}
		}
	}
	if got := StripFramework(`<p data-templstackish="v">`, "T"); got != `<p data-templstackish="v">` {
		t.Errorf("another prefix: %s", got)
	}
	if !slices.Contains(markerKinds, headMarker) {
		t.Errorf("the head marker %q is not among %v", headMarker, markerKinds)
	}
}

// TestStripAttributeMarkers: the attribute markers of every kind of
// browser/testdata/markers.json go when they carry the token, and stay when
// they carry another.
func TestStripAttributeMarkers(t *testing.T) {
	var table struct {
		Kinds []sharedCase `json:"kinds"`
	}
	data, err := os.ReadFile("../../browser/testdata/markers.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	ctx, token := tokenContext()
	kinds := 0
	for _, kind := range table.Kinds {
		if !kind.Valid {
			continue
		}
		kinds++
		marker := `<b data-ts-r1="` + Marker(ctx, kind.Value+" name []") + `">`
		if got := StripFramework(marker, token); got != "<b>" {
			t.Errorf("kind %s: %s", kind.Value, got)
		}
		other := `<b data-ts-r1="OTHER ` + kind.Value + ` name []">`
		if got := StripFramework(other, token); got != other {
			t.Errorf("kind %s of another token: %s", kind.Value, got)
		}
	}
	if kinds < 4 {
		t.Errorf("%d kinds in markers.json", kinds)
	}
}

// FuzzSegments: the segments of any text join to the text again, and the
// readers do not panic on it.
func FuzzSegments(f *testing.F) {
	for _, seed := range []string{
		"", "<", "<!--", "<!---->", "<p a=\"x>\">", "<script>", "<textarea></TEXTAREA", "<a b='", "<!--ts# T n 1 [-->",
		runtimeScriptStart + ` data-templstack-token="T"></script><!--ts# T a.b 1 defer []--><!--/ts# T-->`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, html string) {
		var b strings.Builder
		for seg := range segments(html) {
			if seg.kind == commentSegment {
				b.WriteString("<!--" + seg.text + "-->")
				continue
			}
			b.WriteString(seg.text)
		}
		if b.String() != html {
			t.Errorf("segments(%q) join to %q", html, b.String())
		}
		StripFramework(html, PageToken(html))
		ShardStarts(html, "T")
	})
}

// TestParseLargePage: a page of 5 MiB with 50,000 markers is read, and a
// page in time linear in it.
func TestParseLargePage(t *testing.T) {
	ctx, token := tokenContext()
	start, end := ShardComments(ctx, "x.list", "1", nil, `["10"]`)
	unit := `<p class="c" data-ts-r1="` + Marker(ctx, "b r1 []") + `">` + CommentStart(ctx, "ts$", "r1 []") + "text" + CommentEnd(ctx, "ts$") + "</p>" + start + "<li>a</li>" + end
	page := func(units int) string {
		return runtimeScriptStart + TokenAttribute(ctx) + "></script>" + strings.Repeat(unit, units)
	}
	read := func(page string) (starts []ShardStart, clean string) {
		if got := PageToken(page); got != token {
			t.Fatalf("token %q", got)
		}
		return ShardStarts(page, token), StripFramework(page, token)
	}
	linear(t, "markers", 250, func(n int) func() {
		page := page(n)
		return func() { read(page) }
	})
	starts, clean := read(page(5<<20/len(unit) + 1))
	if len(starts) < 10_000 || strings.Contains(clean, "<!--") {
		t.Errorf("%d starts, %d bytes clean", len(starts), len(clean))
	}
}

// TestStripFramework: the markers of the render's token, the framework's
// attributes, script element and stylesheet go; a marker of another token,
// an application's comment and everything else stay byte for byte.
func TestStripFramework(t *testing.T) {
	ctx, token := tokenContext()
	attributes, headMarker := protocolAttributes(t)
	textStart := CommentStart(ctx, "ts$", "r1 []")
	effect := CommentStart(ctx, "ts!", "c1 a1 []")
	shardStart, shardEnd := ShardComments(ctx, "x.list", "1", nil, `["10"]`)
	var framework strings.Builder
	for _, name := range attributes {
		framework.WriteString(" " + name + `="v"`)
	}
	page := "<!DOCTYPE html>\n<html><head>" +
		// The preload links of ui.Scripts name the runtime directory,
		// which changes with every framework version.
		ModulePreloadStart + `runtime-000000000000000000000000/dom.js">` +
		ModulePreloadStart + `runtime-000000000000000000000000/exprs.js" nonce="N">` +
		RecoverScriptPrefix + `000000000000000000000000/recover.js" defer nonce="N"></script>` +
		runtimeScriptStart + TokenAttribute(ctx) + ` data-templstack-build="B"></script>` +
		StylesheetStart + `styles-abc.css">` +
		"<!--" + headMarker + " " + token + "--><title>T <!--ts$ x--></title><!--/" + headMarker + " " + token + "-->" +
		"</head><body>" +
		`<p class="count" data-ts-r1="` + Marker(ctx, "b r1 []") + `">` + textStart + "0" + CommentEnd(ctx, "ts$") + "</p>" +
		effect + shardStart + "<li>a</li>" + shardEnd +
		"<ul>" + CommentStart(ctx, "ts%r", "") + "<li>r</li>" + CommentEnd(ctx, "ts%r") + "</ul>" +
		`<a href="/x"` + framework.String() + ` data-templstack-reload>x</a>` +
		`<i data-ts-x="b a 1 []" data-ts-y='OTHER b a 1 []'></i>` +
		"<!-- an application's comment --><!--ts$ OTHER r1 []-->" +
		`<script>if (a < b) { x = "<!--ts$ ` + token + ` r1 []-->" }</script>` +
		"<textarea>data-templstack-reload</textarea></body></html>"
	want := "<!DOCTYPE html>\n<html><head>" +
		"<title>T <!--ts$ x--></title>" +
		"</head><body>" +
		`<p class="count">0</p>` +
		"<li>a</li>" +
		"<ul><li>r</li></ul>" +
		`<a href="/x">x</a>` +
		`<i data-ts-x="b a 1 []" data-ts-y='OTHER b a 1 []'></i>` +
		"<!-- an application's comment --><!--ts$ OTHER r1 []-->" +
		`<script>if (a < b) { x = "<!--ts$ ` + token + ` r1 []-->" }</script>` +
		"<textarea>data-templstack-reload</textarea></body></html>"
	if got := StripFramework(page, token); got != want {
		t.Errorf("StripFramework:\n got %s\nwant %s", got, want)
	}
}

// TestStripFrameworkWithoutToken: with no token every marker goes.
// A page that writes its own script element with the plain path ("Page
// that loads the plain path"): its token is read and the element is the
// framework's, as with the runtime directory.
func TestPlainRuntimePath(t *testing.T) {
	ctx, token := tokenContext()
	page := `<html><head>` + PlainRuntimeScriptStart + TokenAttribute(ctx) + `></script>` +
		`<link rel="modulepreload" href="/app.js"></head><body><p>x</p></body></html>`
	if got := PageToken(page); got != token {
		t.Errorf("PageToken = %q, want %q", got, token)
	}
	if got, want := StripFramework(page, token), `<html><head><link rel="modulepreload" href="/app.js"></head><body><p>x</p></body></html>`; got != want {
		t.Errorf("StripFramework =\n%s\nwant\n%s", got, want)
	}
}

func TestStripFrameworkWithoutToken(t *testing.T) {
	withTokens(t, false)
	ctx := context.Background()
	start, end := ShardComments(ctx, "x.list", "1", []string{"defer"}, "[]")
	page := `<p data-ts-r1="b r1 []">` + CommentStart(ctx, "ts$", "r1 []") + "0" + CommentEnd(ctx, "ts$") + "</p>" + start + end + CommentStart(ctx, "ts%r", "") + CommentEnd(ctx, "ts%r") + "<!-- kept -->"
	if got := StripFramework(page, ""); got != "<p>0</p><!-- kept -->" {
		t.Errorf("StripFramework = %s", got)
	}
	if got := ShardStarts(page, ""); len(got) != 1 || got[0].Name != "x.list" || got[0].Payload != "[]" {
		t.Errorf("ShardStarts = %+v", got)
	}
}

// TestSegmentsJoin: the segments of any text join to the text again.
func TestSegmentsJoin(t *testing.T) {
	for _, html := range []string{
		"", "plain", "<", "a < b", "<!-- open", `<p a="x>y" b='>'>t</p>`, "<script>a</script", "<!x>", "<TEXTAREA>x</TeXtArea>",
	} {
		var b strings.Builder
		for seg := range segments(html) {
			if seg.kind == commentSegment {
				b.WriteString("<!--" + seg.text + "-->")
				continue
			}
			b.WriteString(seg.text)
		}
		if b.String() != html {
			t.Errorf("segments(%q) join to %q", html, b.String())
		}
		if got := StripFramework(html, "TOKEN"); got != html {
			t.Errorf("StripFramework(%q) = %q", html, got)
		}
	}
}

// TestShardStartsResolveTable: an argument [id] of a start comment is
// replaced by its entry in the signal table of the page with the token
// (shards.json "resolved"); an inline entry passes through, an identity
// the table lacks stays [id], and a table of another token resolves none.
func TestShardStartsResolveTable(t *testing.T) {
	var table shardTable
	readShared(t, "shards.json", &table)
	if len(table.Resolved) == 0 {
		t.Fatal("no resolved cases")
	}
	for _, c := range table.Resolved {
		page := `<!--ts# TOKEN s.x 1 ` + c.Payload + `--><!--/ts# TOKEN--><!--ts= TOKEN ` + c.Table + `-->`
		starts := ShardStarts(page, "TOKEN")
		if len(starts) != 1 || starts[0].Payload != c.Resolves {
			t.Errorf("%s: %+v, want %s", c.Name, starts, c.Resolves)
		}
		forged := `<!--ts# TOKEN s.x 1 ` + c.Payload + `--><!--/ts# TOKEN--><!--ts= OTHER ` + c.Table + `-->`
		if starts := ShardStarts(forged, "TOKEN"); len(starts) != 1 || starts[0].Payload != c.Payload {
			t.Errorf("%s: a table of another token resolved %+v", c.Name, starts)
		}
	}
}

// TestShardStartsSignals: each start carries the table's signal entries of
// its instance and of the shards nested in it, as [TYPE, value] by
// identity, what the browser's scopedSignals sends; no page-scope or
// derived entry, no entry of an instance that only shares a prefix, and
// none without a table.
func TestShardStartsSignals(t *testing.T) {
	shards := `<!--ts# TOKEN s.x 1 []--><!--ts# TOKEN s.x 1.2 []--><!--/ts# TOKEN--><!--/ts# TOKEN--><!--ts# TOKEN s.x 12 []--><!--/ts# TOKEN--><!--ts# TOKEN s.x 3 []--><!--/ts# TOKEN-->`
	table := `<!--ts= TOKEN {"s":[[0,"i","5"],["1:0","i","1"],["1:1","=","x.d",[["1:0"]]],["1:2","t","go",["q","search","go"]],["1.2:0","b",true],["12:0","i","9"]]}-->`
	want := map[string]string{
		"1":   `{"1.2:0":["b",true],"1:0":["i","1"],"1:2":["t","go"]}`,
		"1.2": `{"1.2:0":["b",true]}`,
		"12":  `{"12:0":["i","9"]}`,
		"3":   "",
	}
	for _, s := range ShardStarts(shards+table, "TOKEN") {
		if s.Signals != want[s.Instance] {
			t.Errorf("instance %s: %s, want %s", s.Instance, s.Signals, want[s.Instance])
		}
	}
	for _, s := range ShardStarts(shards, "TOKEN") {
		if s.Signals != "" {
			t.Errorf("instance %s without a table: %s", s.Instance, s.Signals)
		}
	}
}

// StripFramework drops the signal table of the token and keeps one of
// another token, as the browser ignores it.
func TestStripFrameworkTable(t *testing.T) {
	page := `<p>x</p><!--ts= OTHER {"s":[]}--><!--ts= TOKEN {"s":[[0,"i","1"]]}-->`
	if got, want := StripFramework(page, "TOKEN"), `<p>x</p><!--ts= OTHER {"s":[]}-->`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	// Comments the HTML parser ends early stay as written, and what follows
	// them is markup.
	short := `<p><!--></p><!---><!-- a --!><b>x</b><!--ts= TOKEN {}-->`
	if got, want := StripFramework(short, "TOKEN"), `<p><!--></p><!---><!-- a --!><b>x</b>`; got != want {
		t.Errorf("short comments: got %s, want %s", got, want)
	}
}

// ServerEvents lists the events of the window handlers with the option
// server that carry the token, each once, sorted; others are skipped.
func TestServerEvents(t *testing.T) {
	page := `<div data-ts-a.0="TOK w room:join/server []"></div>` +
		`<i data-ts-a.1='TOK w player:toast/once,server ["5"]'></i>` +
		`<i data-ts-a.2="TOK w player:toast/server []"></i>` +
		`<b data-ts-a.3="TOK e x:elem/server []" data-ts-a.4="OTHER w x:other/server []" data-ts-a.5="TOK w app:saved/once []"></b>`
	if got := ServerEvents(page, "TOK"); !reflect.DeepEqual(got, []string{"player:toast", "room:join"}) {
		t.Errorf("got %q", got)
	}
}

// A tag ends as the HTML parser ends it: at the first ">" outside a value
// in quotes, which only the "=" of an attribute's name opens.
func TestTagEnd(t *testing.T) {
	for _, tag := range []string{
		`<p>`, `</p>`, `<p a>`, `<p a="x>y">`, `<p a='x>"y'>`, `<p a = "x>y">`, `<p a="x"b="y>z">`, `<br/a="x>y"/>`, `</p a="x>y">`,
		`<p =">`, `<p a==">`, `<p a=b=">`, `<p a=b/=">`, `<p="x>`, `<p a">`, `<p "a>`, `<p a=>`, `<p/=">`, `</p =">`, `<p a b=c">`,
	} {
		if got := tagEnd(tag + `x">'>`); got != len(tag) {
			t.Errorf("%s: %d, want %d", tag, got, len(tag))
		}
	}
	for _, open := range []string{`<p`, `<p a="x>`, `<p a='x">`} {
		if got := tagEnd(open); got != len(open) {
			t.Errorf("%s: %d, want all of it", open, got)
		}
	}
}

// attributes reads a start tag's attributes as the HTML tokenizer does, a
// repeated one each time: tagAttributes takes the first.
func TestAttributes(t *testing.T) {
	for tag, want := range map[string][]string{
		`<p>`: nil, `<p/>`: nil, `<p / / >`: nil,
		// No value, white space around "=", a "/" between attributes.
		`<p a>`: {"a", ""}, `<p a b/>`: {"a", "", "b", ""}, "<p\ta\n=\f\"x\"\rb>": {"a", `"x"`, "b", ""}, `<p a= >`: {"a", ""},
		`<p/a=1/b/=2>`: {"a", "1/b/=2"}, `<p/a/b="1"/c>`: {"a", "", "b", `"1"`, "c", ""}, `<p a="1"b='2'c>`: {"a", `"1"`, "b", "'2'", "c", ""},
		// An unquoted value ends at white space or ">", a quoted one at its quote.
		`<p a=/x/ b>`: {"a", "/x/", "b", ""}, `<p a=b"c'd=e<f>`: {"a", `b"c'd=e<f`}, `<p a="b>'c" d='"'>`: {"a", `"b>'c"`, "d", `'"'`}, `<p a=b">`: {"a", `b"`},
		// A quote or "<" in a name, NUL and other control bytes are part of it.
		`<p "a"=b 'c <d>`: {`"a"`, "b", "'c", "", "<d", ""}, "<p a\x00=1 \x0bb\x01=2>": {"a\x00", "1", "\x0bb\x01", "2"}, "<p\x0ba=1 b>": {"b", ""},
		// Names as written, each time.
		`<P A=1 a=2>`: {"A", "1", "a", "2"},
		// An "=" where a name starts is part of it.
		`<p =a=1>`: {"=a", "1"}, `<p =>`: {"=", ""}, `<p = a>`: {"=", "", "a", ""}, `<p ==a>`: {"=", "a"}, `<p === b>`: {"=", "=", "b", ""},
		`<p a="1"=b=2>`: {"a", `"1"`, "=b", "2"}, `<p a/=b>`: {"a", "", "=b", ""}, `<p =">`: {`="`, ""}, `<p a==b>`: {"a", "=b"},
	} {
		var got []string
		for _, a := range attributes(tag) {
			got = append(got, a.name, a.value)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", tag, got, want)
		}
	}
}
