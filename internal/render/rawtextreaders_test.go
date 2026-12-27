package render

import (
	"reflect"
	"strings"
	"testing"
)

// rawTextHolders wrap a text in each element whose content a browser with
// scripting on reads as text, and after a plaintext start tag: what stands
// there is no comment and no tag to the runtime.
var rawTextHolders = map[string]func(string) string{
	"script":    func(s string) string { return "<script>" + s + "</script>" },
	"style":     func(s string) string { return "<style>" + s + "</style>" },
	"textarea":  func(s string) string { return "<textarea>" + s + "</textarea>" },
	"title":     func(s string) string { return "<title>" + s + "</title>" },
	"noscript":  func(s string) string { return "<noscript>" + s + "</noscript>" },
	"xmp":       func(s string) string { return "<xmp>" + s + "</xmp>" },
	"noembed":   func(s string) string { return "<noembed>" + s + "</noembed>" },
	"noframes":  func(s string) string { return "<noframes>" + s + "</noframes>" },
	"iframe":    func(s string) string { return "<iframe>" + s + "</iframe>" },
	"plaintext": func(s string) string { return "<plaintext>" + s },
}

// TestReadersSkipWhatTheBrowserReadsAsText: the readers of a page (the
// token, the shards, the server events, the table, the page without the
// framework's parts) and PlaceTable cut a document alike, by the one list
// of raw text elements: a marker inside one is text to the browser's
// runtime, so no reader reports it, and StripFramework leaves it as data.
func TestReadersSkipWhatTheBrowserReadsAsText(t *testing.T) {
	const token = "TOKEN"
	shard := `<!--ts# ` + token + ` note 1 []--><!--/ts# ` + token + `-->`
	handler := `<i data-ts-ab.1="` + token + ` w app:done/server []"></i>`
	runtime := RuntimeScriptPrefix + `0123456789abcdef01234567/runtime.js" data-templstack-token="` + token + `"></script>`
	table := `<!--ts= ` + token + ` {"s":[[0,"i","1"]],"l":[["feed",3]]}-->`
	for name, hold := range rawTextHolders {
		t.Run(name, func(t *testing.T) {
			if got := ShardStarts("<body>"+hold(shard), token); len(got) != 0 {
				t.Errorf("ShardStarts read a start comment in <%s>: %+v", name, got)
			}
			if got := ServerEvents("<body>"+hold(handler), token); len(got) != 0 {
				t.Errorf("ServerEvents read a handler in <%s>: %v", name, got)
			}
			if got := PageToken("<body>" + hold(runtime)); got != "" {
				t.Errorf("PageToken read a script element in <%s>: %q", name, got)
			}
			if got := TableEntries("<body>"+hold(table), token); got != nil {
				t.Errorf("TableEntries read a table in <%s>: %v", name, got)
			}
			if _, ok := TableLive("<body>"+hold(table), token, "feed"); ok {
				t.Errorf("TableLive read a table in <%s>", name)
			}
			// What a visitor may read as text stays as written: an attribute
			// of the framework and its script element too.
			held := "<body>" + hold(shard+handler+table+`<li data-templstack-key="a">row</li>`+runtime+"after")
			if got := StripFramework(held, token); got != held {
				t.Errorf("StripFramework changed the text of <%s>:\n got %s\nwant %s", name, got, held)
			}
			// PlaceTable sees no end tag in the text either.
			page := "<body>" + hold("</body></html>")
			want := page + table
			if name != "plaintext" {
				page += "</body>"
				want = strings.TrimSuffix(page, "</body>") + table + "</body>"
			}
			if got := string(PlaceTable([]byte(page), table)); got != want {
				t.Errorf("PlaceTable in <%s>:\n got %s\nwant %s", name, got, want)
			}
		})
	}
	// A script start tag shown as text announces no token: the page's own
	// element does, and the page's markers are read with it.
	shown := "<xmp>" + strings.Replace(runtime, token, "SAMPLE", 1) + "</xmp>"
	if got := PageToken("<body>" + shown + shard + runtime); got != token {
		t.Errorf("PageToken read %q, the token of a script tag shown as text", got)
	}
	// Outside raw text every reader reads them.
	page := "<body>" + runtime + shard + handler + table + "</body>"
	if got := ShardStarts(page, token); len(got) != 1 || got[0].Name != "note" {
		t.Errorf("ShardStarts = %+v", got)
	}
	if got := ServerEvents(page, token); len(got) != 1 || got[0] != "app:done" {
		t.Errorf("ServerEvents = %v", got)
	}
	if got := PageToken(page); got != token {
		t.Errorf("PageToken = %q", got)
	}
	if got := StripFramework(page, token); got != "<body><i></i></body>" {
		t.Errorf("StripFramework = %q", got)
	}
}

// TestReadersSkipTemplateContent: the runtime walks the document's nodes,
// and a template's content is no part of them (it is the fragment of the
// element's content property, which no walk of the document reaches): a
// marker there is bound by nothing, so no reader reports it. The template
// element itself is in the document, with its attributes. StripFramework
// cleans the content as the rest: its markers are markup no visitor reads.
func TestReadersSkipTemplateContent(t *testing.T) {
	const token = "TOKEN"
	shard := `<!--ts# ` + token + ` note 1 []--><!--/ts# ` + token + `-->`
	handler := `<i data-ts-ab.1="` + token + ` w app:done/server []"></i>`
	runtime := RuntimeScriptPrefix + `0123456789abcdef01234567/runtime.js" data-templstack-token="` + token + `"></script>`
	table := `<!--ts= ` + token + ` {"s":[[0,"i","1"]],"l":[["feed",3]]}-->`
	for name, page := range map[string]string{
		"a template":           "<body><template>" + runtime + shard + handler + table + "</template>",
		"a nested template":    "<body><template><template></template>" + runtime + shard + handler + table + "</template>",
		"an end tag as text":   "<body><template><!-- </template> --><script>'</template>'</script>" + runtime + shard + handler + table + "</template>",
		"an unclosed template": "<body><template><p>" + runtime + shard + handler + table + "</body></html>",
		"upper case":           "<body><TEMPLATE>" + runtime + shard + handler + table + "</TEMPLATE>",
	} {
		t.Run(name, func(t *testing.T) {
			if got := ShardStarts(page, token); len(got) != 0 {
				t.Errorf("ShardStarts read a start comment in a template: %+v", got)
			}
			if got := ServerEvents(page, token); len(got) != 0 {
				t.Errorf("ServerEvents read a handler in a template: %v", got)
			}
			if got := PageToken(page); got != "" {
				t.Errorf("PageToken read a script element in a template: %q", got)
			}
			if got := TableEntries(page, token); got != nil {
				t.Errorf("TableEntries read a table in a template: %v", got)
			}
			if _, ok := TableLive(page, token, "feed"); ok {
				t.Error("TableLive read a table in a template")
			}
			if got := StripFramework(page, token); strings.Contains(got, token) || !strings.Contains(got, "<i></i>") {
				t.Errorf("StripFramework left the framework's markup in a template: %s", got)
			}
		})
	}
	// After the template the document goes on; a stray end tag opens none.
	page := "<body></template><template>" + shard + "</template>" + runtime + shard + handler + table + "</body>"
	if got := ShardStarts(page, token); len(got) != 1 {
		t.Errorf("ShardStarts after a template = %+v", got)
	}
	if got := ServerEvents(page, token); len(got) != 1 {
		t.Errorf("ServerEvents after a template = %v", got)
	}
	if got := PageToken(page); got != token {
		t.Errorf("PageToken after a template = %q", got)
	}
	if gen, ok := TableLive(page, token, "feed"); !ok || gen != 3 {
		t.Errorf("TableLive after a template = %d, %v", gen, ok)
	}
	// The template element is an element of the document: a handler on it
	// is one the runtime binds.
	on := `<template data-ts-ab.1="` + token + ` w app:done/server []"><i data-ts-ab.2="` + token + ` w app:other/server []"></i></template>`
	if got := ServerEvents(on, token); len(got) != 1 || got[0] != "app:done" {
		t.Errorf("ServerEvents on a template element = %v", got)
	}
}

// TestPageTokenOfDisagreeingScripts: the runtime binds nothing on a page
// whose own script elements announce several tokens, or of which one
// announces none or an empty one (browser/ownScript.js readToken).
func TestPageTokenOfDisagreeingScripts(t *testing.T) {
	const own = PlainRuntimeScriptStart + ` data-templstack-token="TOKEN"></script>`
	const url = AssetsPath + "runtime-0123456789abcdef01234567/runtime.js"
	const directory = `<script type="module" src="` + url + `" nonce="N" data-templstack-token="TOKEN"></script>`
	for name, c := range map[string]struct{ page, want string }{
		"one":                {own, "TOKEN"},
		"two alike":          {own + own, "TOKEN"},
		"another token":      {own + PlainRuntimeScriptStart + ` data-templstack-token="OTHER"></script>`, ""},
		"none after":         {own + PlainRuntimeScriptStart + `></script>`, ""},
		"none before":        {PlainRuntimeScriptStart + `></script>` + own, ""},
		"an empty one":       {PlainRuntimeScriptStart + ` data-templstack-token=""></script>`, ""},
		"an attribute twice": {PlainRuntimeScriptStart + ` data-templstack-token="TOKEN" data-templstack-token="OTHER"></script>`, "TOKEN"},
		// Another URL of the runtime is another module, which reads its own
		// elements alone.
		"beside the plain one without a token": {directory + PlainRuntimeScriptStart + `></script>`, "TOKEN"},
		"beside the plain one of another":      {directory + PlainRuntimeScriptStart + ` data-templstack-token="OTHER"></script>`, "TOKEN"},
		"after the plain one without a token":  {PlainRuntimeScriptStart + `></script>` + directory, "TOKEN"},
		// Every element of the same URL counts, however it is written.
		"planted without a type":     {directory + `<script src="` + url + `" data-templstack-token="X"></script>`, ""},
		"planted in upper case":      {directory + `<SCRIPT TYPE="MODULE" SRC="` + url + `" DATA-TEMPLSTACK-TOKEN="X"></SCRIPT>`, ""},
		"planted in another order":   {directory + `<script data-templstack-token='X' src='` + url + `' type=module></script>`, ""},
		"planted before":             {`<script src=` + url + `></script>` + directory, ""},
		"planted with a query":       {directory + `<script src="` + url + `?a#b" data-templstack-token="X"></script>`, ""},
		"planted by a longer path":   {directory + `<script src=" /x/..\_templstack&#47;` + strings.TrimPrefix(url, AssetsPath) + `"></script>`, ""},
		"planted by an absolute URL": {directory + `<script src="https://localhost` + url + `"></script>`, ""},
		// Elements of no runtime count for nothing.
		"another host's":        {directory + `<script src="//cdn.example` + url + `"></script>`, "TOKEN"},
		"another file":          {directory + `<script src="` + url + `.map"></script><script src="` + AssetsPath + `x/runtime.js"></script>`, "TOKEN"},
		"an escaped path":       {directory + `<script src="/%5Ftemplstack/` + strings.TrimPrefix(url, AssetsPath) + `"></script>`, "TOKEN"},
		"no src":                {directory + `<script data-templstack-token="X"></script>`, "TOKEN"},
		"none that is a module": {`<script src="` + url + `" data-templstack-token="X"></script>`, ""},
		"another in a holder":   {own + "<xmp>" + PlainRuntimeScriptStart + "></script></xmp><template>" + PlainRuntimeScriptStart + "></script></template>", "TOKEN"},
	} {
		if got := PageToken("<body>" + c.page); got != c.want {
			t.Errorf("%s: PageToken = %q, want %q", name, got, c.want)
		}
	}
}

// TestRuntimeScripts: the attributes of the elements of the one URL the page
// runs, in document order; none of another script, a text, a comment or a
// template.
func TestRuntimeScripts(t *testing.T) {
	own, plain := runtimeScriptStart+` nonce="N">`, PlainRuntimeScriptStart+">"
	for _, hold := range rawTextHolders {
		held := "<body>" + hold(plain)
		if got := RuntimeScripts(held); len(got) != 0 {
			t.Errorf("RuntimeScripts(%s) = %q", held, got)
		}
	}
	src := AssetsPath + "runtime-000000000000000000000000/runtime.js"
	page := "<head>" + own + "</script>" + RecoverScriptPrefix + `0/recover.js"></script></head><body><!--` + own + "--><template>" + own + "</script></template>" +
		plain + "</script><SCRIPT SRC=" + src + ` Nonce="&amp;"></script>`
	want := []map[string]string{{"type": "module", "src": src, "nonce": "N"}, {"src": src, "nonce": "&"}}
	if got := RuntimeScripts(page); !reflect.DeepEqual(got, want) {
		t.Errorf("RuntimeScripts = %q, want %q", got, want)
	}
}
