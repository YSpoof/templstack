package ui

import (
	"net/http"
	"strings"
	"testing"
)

// The head digest's conditions at render, element by element, as a page's
// view meets them at generation: each element the server refuses here
// stops the view of the page that holds it with the same reason, and each
// it accepts builds one (internal/templgen gapshead_test.go,
// TestHeadDigestAgrees, same cases by name).
func TestPageHeadDigestTwin(t *testing.T) {
	const token = "TOKENTOKENTOKENTOKENTOKEN2"
	const counts = "which counts toward the head digest"
	const dataBlock = "a data block; put it in the page's body: a head that differs from page to page makes every navigation a document load"
	for _, test := range []struct{ name, block, want string }{
		{"PreloadStyle", `<link rel="preload" as="style" href="/a.css">`, `<link rel="preload" as="style" ...>, ` + counts},
		{"PreloadStyleSpaced", `<link rel="preload" as=" STYLE " href="/a.css">`, `<link rel="preload" as=" style " ...>, ` + counts},
		{"LinkOnload", `<link rel="icon" href="/i.png" onload="this.rel='stylesheet'">`, `<link rel="icon" ...>, ` + counts},
		{"LinkOnloadCapitals", `<link rel="icon" href="/i.png" ONLOAD="x()">`, `<link rel="icon" ...>, ` + counts},
		{"MetaViewport", `<meta name="viewport" content="width=device-width">`, `<meta name="viewport" ...>, ` + counts},
		{"MetaThemeProperty", `<meta name="description" property="theme-color" content="x">`, `<meta name="description" property="theme-color" ...>, ` + counts},
		{"MetaCharset", `<meta charset="utf-8">`, `<meta ...>, ` + counts},
		{"MetaContentOnly", `<meta content="x">`, `<meta ...>, ` + counts},
		{"MetaItemprop", `<meta itemprop="name" content="x">`, ""},
		{"PreloadScript", `<link rel="preload" as="script" href="/a.js">`, ""},
		{"MetaDescribedTwice", `<meta name="Description " property="og:title" content="x">`, ""},
		{"HeadEntity", `<meta name="d&#101;scription" content="x">`, ""},
		{"HeadEntityContent", `<meta name="description" content="a &amp; b">`, ""},
		{"HeadDataBlock", `<script type="application/ld+json">{"@type":"Thing"}</script>`, `ui.Head holds <script type="application/ld+json">, ` + dataBlock},
		{"HeadDataBlockSpaced", `<script type=" Application/JSON ">{}</script>`, `ui.Head holds <script type="application/json">, ` + dataBlock},
		{"HeadScript", `<script src="/x.js"></script>`, "ui.Head holds <script>, " + counts},
	} {
		_, err := readBlock([]byte(test.block), token)
		switch {
		case test.want == "" && err != nil:
			t.Errorf("%s: %v, want accepted", test.name, err)
		case test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)):
			t.Errorf("%s: %v, want %q", test.name, err, test.want)
		}
	}
}

// A page whose ui.Head holds a link with an event attribute fails as any
// failing page, and so does one with a meta without name, property or
// itemprop: the render's rule, not only readBlock's.
func TestPageHeadDigestTwinPage(t *testing.T) {
	for _, block := range []string{`<link rel="icon" href="/i.png" onload="x()"/>`, `<meta charset="utf-8"/>`} {
		logged := captureCallLog(t)
		rec := servePageHead(headLayout("", nil, headBlock(block)), text("<h1>failed</h1>"))
		if rec.Code != http.StatusInternalServerError || rec.Body.String() != "<h1>failed</h1>" {
			t.Errorf("%s: %d %q", block, rec.Code, rec.Body)
		}
		if !strings.Contains(logged.String(), "head digest") {
			t.Errorf("%s: log %q", block, logged)
		}
	}
}
