package ui

import (
	"bytes"
	"encoding/json/v2"
	"html"
	"os"
	"slices"
	"strings"
	"testing"
)

// headKeyCases are the key cases of browser/testdata/headmerge.json: the
// markup of one head element each.
var headKeyCases = []string{
	`<title>First post</title>`,
	`<title>a &lt;b&gt; &amp; &#34;c&#34; &#39;d&#39;</title>`,
	`<meta name="description" content="x">`,
	`<meta name="Description" content="x">`,
	`<META NAME=robots content=index>`,
	`<meta name=" keywords " content="a">`,
	`<meta name="author" property="og:title" content="x">`,
	`<meta property="og:title" name="author" content="x">`,
	`<meta property="OG:Image" content="1">`,
	`<meta itemprop="name" content="x">`,
	`<meta property="og:type" itemprop="name">`,
	`<meta name="" property="og:x">`,
	`<meta content="no key">`,
	`<meta name="&#68;escription" content="entity">`,
	`<meta name='it&#39;s' content="single quotes">`,
	`<meta name="a&quot;b" content="a quote">`,
	`<meta name="x" name="y">`,
	"<meta name=\"\u00a0og:site_name\u0085\" content=\"Go's white space\">",
	"<meta name=\"\ufeffog:site_name\" content=\"not Go's white space\">",
	`<meta name="ÉTÉ" content="A to Z alone">`,
	`<link rel="canonical" href="/a">`,
	`<link rel="Canonical" href="/a">`,
	`<link rel="  alternate   ICON " href="/i.png">`,
	"<link rel=\"alternate\tIcon\n\" href=\"/i.png\">",
	`<link rel="preload" as="font" href="/f.woff2" crossorigin>`,
	`<link rel="alternate" hreflang="en" href="/en" as="document">`,
	`<link href="/no-rel">`,
	`<link rel="" href="/empty-rel">`,
}

// headMergeTable is browser/testdata/headmerge.json.
type headMergeTable struct {
	// Keys: an element's markup, its name and attributes as the browser's
	// parser reads them (names in lower case, the first of a repeated
	// name, values decoded), and its key (tag.key).
	Keys []headKeyCase `json:"keys"`
	// Merge: the head's own elements, the blocks before the page region,
	// the page's, those after, each element [KEY, HTML], and their merge
	// (mergeHead).
	Merge []headMergeCase `json:"merge"`
}

type headKeyCase struct {
	HTML  string      `json:"html"`
	Name  string      `json:"name"`
	Attrs [][2]string `json:"attrs"`
	Key   string      `json:"key"`
}

type headMergeCase struct {
	Name    string        `json:"name"`
	Literal [][2]string   `json:"literal"`
	Before  [][][2]string `json:"before"`
	Page    [][][2]string `json:"page"`
	After   [][][2]string `json:"after"`
	Merged  [][2]string   `json:"merged"`
}

// pairs returns list as [KEY, HTML] pairs.
func pairs(list []headElement) [][2]string {
	out := [][2]string{}
	for _, e := range list {
		out = append(out, [2]string{e.key, string(e.html)})
	}
	return out
}

// headMergeCases builds the table from headKeyCases and splitCases.
func headMergeCases(t *testing.T) headMergeTable {
	var table headMergeTable
	for _, markup := range headKeyCases {
		b := []byte(markup)
		tg, ok := scanTag(b, string(asciiLower(b)), 0)
		if !ok {
			t.Fatalf("%s does not scan", markup)
		}
		c := headKeyCase{HTML: markup, Name: tg.name, Attrs: [][2]string{}, Key: tg.key()}
		for _, a := range tg.attrs {
			if slices.ContainsFunc(c.Attrs, func(p [2]string) bool { return p[0] == a.name }) {
				continue
			}
			value := ""
			if a.valueStart >= 0 {
				value = html.UnescapeString(markup[a.valueStart:a.valueEnd])
			}
			c.Attrs = append(c.Attrs, [2]string{a.name, value})
		}
		table.Keys = append(table.Keys, c)
	}
	for _, c := range splitCases {
		blocks := func(list []string) [][][2]string {
			out := [][][2]string{}
			for _, markup := range list {
				out = append(out, pairs(elements(t, markup)))
			}
			return out
		}
		var all [][]headElement
		for _, markup := range append(append(append([]string{c.literal}, c.before...), c.page...), c.after...) {
			all = append(all, elements(t, markup))
		}
		table.Merge = append(table.Merge, headMergeCase{
			Name: c.name, Literal: pairs(elements(t, c.literal)),
			Before: blocks(c.before), Page: blocks(c.page), After: blocks(c.after),
			Merged: pairs(mergeHead(all)),
		})
	}
	return table
}

// encodeHeadMerge writes table one case per line.
func encodeHeadMerge(t *testing.T, table headMergeTable) []byte {
	var b bytes.Buffer
	section := func(name string, cases []any, last bool) {
		b.WriteString("  \"" + name + "\": [\n")
		for i, c := range cases {
			line, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			b.WriteString("    " + string(line))
			if i < len(cases)-1 {
				b.WriteString(",")
			}
			b.WriteString("\n")
		}
		b.WriteString("  ]")
		if !last {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	var keys, merge []any
	for _, c := range table.Keys {
		keys = append(keys, c)
	}
	for _, c := range table.Merge {
		merge = append(merge, c)
	}
	b.WriteString("{\n")
	section("keys", keys, false)
	section("merge", merge, true)
	b.WriteString("}\n")
	return b.Bytes()
}

// Rule "the head merge has one twin": the key of each head element and the
// merge of each case are the server's (tag.key, mergeHead), as
// browser/testdata/headmerge.json holds them for the browser's twins
// (browser/viewHead.js, browser/test/viewHead.test.mjs). UPDATE_GOLDEN=1
// rewrites the table from the cases.
func TestHeadMergeTable(t *testing.T) {
	want := encodeHeadMerge(t, headMergeCases(t))
	const path = "../browser/testdata/headmerge.json"
	got, err := os.ReadFile(path)
	if err == nil && bytes.Equal(got, want) {
		return
	}
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Errorf("%s (%v) is not the server's (UPDATE_GOLDEN=1 rewrites it); it should be:\n%s", path, err, strings.TrimSpace(string(want)))
}
